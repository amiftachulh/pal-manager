package webserver

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"path"
	"strings"
	"time"

	"github.com/alexedwards/argon2id"
	"github.com/amiftachulh/pal-manager/internal/palserver"
	"github.com/google/uuid"
)

func (s *WebServer) handleLogin(w http.ResponseWriter, r *http.Request) {
	type request struct {
		Password string `json:"password"`
	}

	var req request
	err := readJSON(w, r, &req)
	if err != nil {
		badRequest(w, err)
		return
	}

	v := newValidator()
	v.CheckField(req.Password != "", "password", "Password is required")
	if !v.Valid() {
		validationError(w, v)
		return
	}

	match, err := argon2id.ComparePasswordAndHash(req.Password, s.passwordHash)
	if err != nil {
		serverError(w)
		return
	}
	if !match {
		writeJSON(w, http.StatusUnauthorized, errorResponse{
			Message: "Invalid password",
		})
		return
	}

	token, err := generateJWT(s.jwtSecret)
	if err != nil {
		serverError(w)
		return
	}

	type response struct {
		Token string `json:"token"`
	}

	writeJSON(w, http.StatusOK, response{Token: token})
}

func (s *WebServer) handleCheck(w http.ResponseWriter, r *http.Request) {
	user, err := getJWTCLaims(r.Context())
	if err != nil {
		serverError(w)
		return
	}

	type response struct {
		ID string `json:"id"`
	}

	writeJSON(w, http.StatusOK, response{ID: user.Subject})
}

func (s *WebServer) handleEvents(w http.ResponseWriter, r *http.Request) {
	claims, err := getJWTCLaims(r.Context())
	if err != nil {
		serverError(w)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")

	rc := http.NewResponseController(w)

	// send initial state
	initialState := s.palServer.GetStatus()
	body, err := json.Marshal(initialState)
	if err != nil {
		serverError(w)
		return
	}
	_, err = fmt.Fprintf(w, "data: %s\n\n", body)
	if err != nil {
		serverError(w)
		return
	}
	err = rc.Flush()
	if err != nil {
		serverError(w)
		return
	}

	client := &SSEClient{
		connID: uuid.NewString(),
		userID: claims.Subject,
		stream: make(chan string, 10),
	}

	s.hub.Register(client)

	defer func() {
		log.Printf("[SSE] Closing connection: %s", client.connID)
		s.hub.Unregister(client.connID)
	}()

	var expiryTimer *time.Timer
	if claims.ExpiresAt != nil {
		expiryTimer = time.NewTimer(time.Until(claims.ExpiresAt.Time))
		defer expiryTimer.Stop()
	}

	for {
		select {
		case <-r.Context().Done():
			log.Printf("[SSE] Context cancelled: %s", client.connID)
			return

		case <-expiryTimer.C:
			log.Printf("[SSE] JWT expired, closing connection: %s", client.connID)
			_, err := fmt.Fprintf(w, "event: close\ndata: {}\n\n")
			if err != nil {
				return
			}

			err = rc.Flush()
			if err != nil {
				return
			}

			s.hub.Unregister(client.connID)
			return

		case msg, ok := <-client.stream:
			if !ok {
				return
			}

			_, err := fmt.Fprintf(w, "data: %s\n\n", msg)
			if err != nil {
				return
			}

			err = rc.Flush()
			if err != nil {
				return
			}
		}
	}
}

func (s *WebServer) handleStart(w http.ResponseWriter, _ *http.Request) {
	type response struct {
		State string `json:"state"`
	}

	err := s.palServer.Start()
	if err != nil {
		if errors.Is(err, palserver.ErrInvalidTransition) {
			writeJSON(w, http.StatusConflict, s.palServer.GetStatus())
		}
		serverError(w)
		return
	}

	writeJSON(w, http.StatusOK, s.palServer.GetStatus())
}

func (s *WebServer) handleStop(w http.ResponseWriter, r *http.Request) {
	type response struct {
		State string `json:"state"`
	}

	err := s.palServer.Stop(r.Context())
	if err != nil {
		if errors.Is(err, palserver.ErrInvalidTransition) {
			writeJSON(w, http.StatusConflict, s.palServer.GetStatus())
		}
		serverError(w)
		return
	}

	writeJSON(w, http.StatusOK, s.palServer.GetStatus())
}

func spaHandler(static fs.FS) http.HandlerFunc {
	fileServer := http.FileServer(http.FS(static))
	return func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		if name == "" {
			name = "."
		}
		if f, err := static.Open(name); err == nil {
			f.Close()
			fileServer.ServeHTTP(w, r)
			return
		}
		r.URL.Path = "/"
		fileServer.ServeHTTP(w, r)
	}
}

func handleNotFound(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusNotFound, errorResponse{
		Message: "Not found",
	})
}

func handleMethodNotAllowed(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusMethodNotAllowed, errorResponse{
		Message: "Method not allowed",
	})
}
