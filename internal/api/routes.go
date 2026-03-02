package api

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
)

func (s *Server) setupRoutes() {
	s.router.Route("/api/v1", func(r chi.Router) {
		// Health check — always public, always fast
		r.Get("/health", s.handleHealth)

		// Auth routes (Phase 6)
		r.Route("/auth", func(r chi.Router) {
			// r.Post("/register", s.handleRegister)
			// r.Post("/login", s.handleLogin)
		})

		// Post routes (Phase 5 + 6)
		r.Route("/posts", func(r chi.Router) {
			// Protected routes will go here
			// r.Post("/", s.handleCreatePost)
			// r.Get("/", s.handleListPosts)
			// r.Get("/{id}", s.handleGetPost)
			// r.Put("/{id}", s.handleUpdatePost)
			// r.Delete("/{id}", s.handleDeletePost)
		})
	})
}

type healthResponse struct {
	Status    string `json:"status"`
	Timestamp string `json:"timestamp"`
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, healthResponse{
		Status:    "ok",
		Timestamp: time.Now().UTC().Format(time.RFC3339),
	})
}
