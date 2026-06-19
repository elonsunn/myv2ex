package api

import (
	"context"
	"net/http"
	"strings"
)

// contextKey is an unexported type so our context keys never collide with
// keys defined in other packages.
type contextKey string

const userIDKey contextKey = "userID"

// authMiddleware rejects the request unless a valid Bearer token is present.
func (s *Server) authMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		userID, ok := s.userIDFromRequest(r)
		if !ok {
			writeError(w, http.StatusUnauthorized, "authentication required")
			return
		}
		ctx := context.WithValue(r.Context(), userIDKey, userID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// optionalAuth attaches the user id to the context when a valid token is
// present, but allows anonymous requests through. Useful for endpoints that
// return extra data (e.g. "favorited") for logged-in users.
func (s *Server) optionalAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if userID, ok := s.userIDFromRequest(r); ok {
			r = r.WithContext(context.WithValue(r.Context(), userIDKey, userID))
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) userIDFromRequest(r *http.Request) (int64, bool) {
	const prefix = "Bearer "
	header := r.Header.Get("Authorization")
	if !strings.HasPrefix(header, prefix) {
		return 0, false
	}
	userID, err := s.tokens.Parse(strings.TrimPrefix(header, prefix))
	if err != nil {
		return 0, false
	}
	return userID, true
}

// userIDFromContext reads the authenticated user id placed by the middleware.
func userIDFromContext(ctx context.Context) (int64, bool) {
	id, ok := ctx.Value(userIDKey).(int64)
	return id, ok
}
