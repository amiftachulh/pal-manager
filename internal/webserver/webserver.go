package webserver

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"strconv"
	"time"

	"github.com/amiftachulh/pal-manager/internal/config"
	"github.com/amiftachulh/pal-manager/internal/palserver"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type WebServer struct {
	palServer    *palserver.PalServer
	hub          *Hub
	port         string
	passwordHash string
	jwtSecret    string
	static       fs.FS
}

func New(cfg config.Web, palServer *palserver.PalServer, hub *Hub, static fs.FS) *WebServer {
	return &WebServer{
		palServer:    palServer,
		hub:          hub,
		port:         strconv.Itoa(cfg.Port),
		passwordHash: cfg.PasswordHash,
		jwtSecret:    cfg.JWTSecret,
		static:       static,
	}
}

func (s *WebServer) Start(ctx context.Context) error {
	r := chi.NewRouter()

	r.Use(middleware.Recoverer)

	r.Route("/api", func(r chi.Router) {
		r.Route("/auth", func(r chi.Router) {
			r.Post("/login", s.handleLogin)

			r.Group(func(r chi.Router) {
				r.Use(s.authenticate)
				r.Get("/check", s.handleCheck)
			})
		})

		r.Route("/server", func(r chi.Router) {
			r.Group(func(r chi.Router) {
				r.Use(s.authenticate)
				r.Post("/start", s.handleStart)
				r.Post("/stop", s.handleStop)
			})

			r.Group(func(r chi.Router) {
				r.Use(s.authenticateSSE)
				r.Get("/events", s.handleEvents)
			})
		})
	})

	r.Get("/*", spaHandler(s.static))

	r.NotFound(handleNotFound)
	r.MethodNotAllowed(handleMethodNotAllowed)

	srv := &http.Server{
		Addr:    ":" + s.port,
		Handler: r,
	}

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		srv.Shutdown(shutdownCtx)
	}()

	fmt.Printf("Web server is running on port %s\n", s.port)

	err := srv.ListenAndServe()
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}

	return nil
}
