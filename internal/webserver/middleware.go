package webserver

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/golang-jwt/jwt/v5"
)

type contextKey string

const userContextKey contextKey = "user"

func (s *WebServer) authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			writeJSON(w, http.StatusUnauthorized, errorResponse{
				Message: "Missing Authorization header",
			})
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			writeJSON(w, http.StatusUnauthorized, errorResponse{
				Message: "Invalid Authorization header format",
			})
			return
		}
		tokenStr := parts[1]

		claims, err := verifyJWT(tokenStr, s.jwtSecret)
		if err != nil {
			writeJSON(w, http.StatusUnauthorized, errorResponse{
				Message: "Invalid token",
			})
			return
		}

		ctx := context.WithValue(r.Context(), userContextKey, claims)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (s *WebServer) authenticateSSE(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tokenStr := r.URL.Query().Get("token")
		if tokenStr == "" {
			writeJSON(w, http.StatusUnauthorized, errorResponse{
				Message: "Missing token query parameter",
			})
			return
		}

		claims, err := verifyJWT(tokenStr, s.jwtSecret)
		if err != nil {
			writeJSON(w, http.StatusUnauthorized, errorResponse{
				Message: "Invalid token",
			})
			return
		}

		ctx := context.WithValue(r.Context(), userContextKey, claims)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

var ErrNoUserInContext = errors.New("no user found in context")

func getJWTCLaims(ctx context.Context) (*jwt.RegisteredClaims, error) {
	claims, ok := ctx.Value(userContextKey).(*jwt.RegisteredClaims)
	if !ok {
		return nil, ErrNoUserInContext
	}
	return claims, nil
}
