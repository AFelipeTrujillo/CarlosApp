package httpserver

import (
	"context"
	"net/http"

	"carlosapp/domain"
	"carlosapp/infrastructure/auth"
	"carlosapp/services"
)

type contextKey string

const userContextKey contextKey = "user"

// Server wires routes and authentication middleware.
type Server struct {
	handlers *Handlers
	auth     *services.AuthService
}

func NewServer(handlers *Handlers, authService *services.AuthService) *Server {
	return &Server{handlers: handlers, auth: authService}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /login", s.handlers.LoginForm)
	mux.HandleFunc("POST /login", s.handlers.Login)
	mux.HandleFunc("POST /logout", s.handlers.Logout)
	mux.Handle("GET /{$}", s.requireUser(s.handlers.Feed))
	mux.Handle("GET /posts/new", s.requireUser(s.handlers.NewPostForm))
	mux.Handle("POST /posts", s.requireUser(s.handlers.CreatePost))
	mux.Handle("GET /posts/{slug}", s.requireUser(s.handlers.ShowPost))
	mux.Handle("GET /posts/{slug}/edit", s.requireUser(s.handlers.EditPostForm))
	mux.Handle("POST /posts/{slug}", s.requireUser(s.handlers.UpdatePost))
	mux.Handle("GET /posts/{slug}/delete", s.requireUser(s.handlers.ConfirmDeletePost))
	mux.Handle("POST /posts/{slug}/delete", s.requireUser(s.handlers.DeletePost))
	mux.Handle("GET /tags/{name}", s.requireUser(s.handlers.ShowTag))
	return mux
}

func (s *Server) requireUser(next func(http.ResponseWriter, *http.Request, domain.User)) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie(auth.SessionCookieName)
		if err != nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		user, err := s.auth.CurrentUser(r.Context(), cookie.Value)
		if err != nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		next(w, r.WithContext(context.WithValue(r.Context(), userContextKey, user)), user)
	})
}
