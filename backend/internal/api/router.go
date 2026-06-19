package api

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
)

// Router builds the full HTTP routing tree with middleware.
func (s *Server) Router() http.Handler {
	r := chi.NewRouter()

	// Cross-cutting middleware applied to every request.
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{s.cfg.CORSOrigin},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		AllowCredentials: false,
		MaxAge:           300,
	}))

	r.Get("/health", s.handleHealth)

	r.Route("/api", func(r chi.Router) {
		// ---- Auth (public) ----
		r.Post("/auth/register", s.handleRegister)
		r.Post("/auth/login", s.handleLogin)

		// ---- Nodes (public) ----
		r.Get("/nodes", s.handleListNodes)
		r.Get("/nodes/{name}", s.handleGetNode)
		r.Get("/nodes/{name}/topics", s.handleListNodeTopics)

		// ---- Topics ----
		r.With(s.optionalAuth).Get("/topics", s.handleListTopics)
		r.With(s.optionalAuth).Get("/topics/{id}", s.handleGetTopic)
		r.Get("/topics/{id}/replies", s.handleListReplies)
		r.With(s.authMiddleware).Post("/topics", s.handleCreateTopic)
		r.With(s.authMiddleware).Post("/topics/{id}/replies", s.handleCreateReply)

		// ---- Favorites (auth) ----
		r.With(s.authMiddleware).Put("/topics/{id}/favorite", s.handleAddFavorite)
		r.With(s.authMiddleware).Delete("/topics/{id}/favorite", s.handleRemoveFavorite)
		r.With(s.authMiddleware).Get("/me/favorites", s.handleListFavorites)

		// ---- Notifications (auth) ----
		r.With(s.authMiddleware).Get("/me/notifications", s.handleListNotifications)
		r.With(s.authMiddleware).Get("/me/notifications/unread-count", s.handleUnreadCount)
		r.With(s.authMiddleware).Post("/me/notifications/{id}/read", s.handleMarkRead)
		r.With(s.authMiddleware).Post("/me/notifications/read-all", s.handleMarkAllRead)

		// ---- Profile ----
		r.With(s.authMiddleware).Get("/me", s.handleMe)
		r.With(s.authMiddleware).Put("/me", s.handleUpdateProfile)
		r.Get("/users/{username}", s.handleGetUser)
		r.Get("/users/{username}/topics", s.handleListUserTopics)

		// ---- Search (public) ----
		r.Get("/search", s.handleSearch)
	})

	return r
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	if err := s.pool.Ping(r.Context()); err != nil {
		writeError(w, http.StatusServiceUnavailable, "database unavailable")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
