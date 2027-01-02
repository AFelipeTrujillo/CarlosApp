package httpserver

import (
	"errors"
	"html/template"
	"net/http"
	"strings"

	"carlosapp/domain"
	"carlosapp/infrastructure/auth"
	"carlosapp/infrastructure/http/templates"
	"carlosapp/services"
)

type pageData struct {
	Title     string
	User      *domain.User
	Error     string
	Posts     []domain.Post
	Post      domain.Post
	BodyHTML  template.HTML
	CanEdit   bool
	Action    string
	Heading   string
	Message   string
	TagsValue string
}

// Handlers serves the HTML application.
type Handlers struct {
	auth     *services.AuthService
	posts    *services.PostService
	renderer domain.MarkdownRenderer
	pages    map[string]*template.Template
}

func NewHandlers(authService *services.AuthService, postService *services.PostService, renderer domain.MarkdownRenderer) (*Handlers, error) {
	pages := map[string]*template.Template{}
	for _, name := range []string{"login.html", "feed.html", "post.html", "editor.html", "delete.html", "message.html", "tag.html"} {
		tmpl, err := template.ParseFS(templates.FS, "layout.html", name)
		if err != nil {
			return nil, err
		}
		pages[name] = tmpl
	}
	return &Handlers{auth: authService, posts: postService, renderer: renderer, pages: pages}, nil
}

func (h *Handlers) render(w http.ResponseWriter, status int, page string, data pageData) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if err := h.pages[page].ExecuteTemplate(w, "layout", data); err != nil {
		http.Error(w, "error interno", http.StatusInternalServerError)
	}
}

func (h *Handlers) LoginForm(w http.ResponseWriter, r *http.Request) {
	h.render(w, http.StatusOK, "login.html", pageData{Title: "Iniciar sesión"})
}

func (h *Handlers) Login(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		h.render(w, http.StatusBadRequest, "login.html", pageData{Title: "Iniciar sesión", Error: "No se pudo leer el formulario."})
		return
	}
	session, err := h.auth.Login(r.Context(), r.FormValue("username"), r.FormValue("password"))
	if err != nil {
		h.render(w, http.StatusUnauthorized, "login.html", pageData{Title: "Iniciar sesión", Error: "Usuario o contraseña incorrectos."})
		return
	}
	auth.SetSessionCookie(w, session.Token)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (h *Handlers) Logout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(auth.SessionCookieName); err == nil {
		_ = h.auth.Logout(cookie.Value)
	}
	auth.ClearSessionCookie(w)
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

func (h *Handlers) Feed(w http.ResponseWriter, r *http.Request, user domain.User) {
	posts, err := h.posts.List(r.Context(), user)
	if err != nil {
		h.render(w, http.StatusInternalServerError, "message.html", pageData{Title: "Error", User: &user, Heading: "Error", Message: "No se pudieron cargar las publicaciones."})
		return
	}
	h.render(w, http.StatusOK, "feed.html", pageData{Title: "Publicaciones", User: &user, Posts: posts})
}

func (h *Handlers) NewPostForm(w http.ResponseWriter, r *http.Request, user domain.User) {
	h.render(w, http.StatusOK, "editor.html", pageData{
		Title:  "Nuevo post",
		User:   &user,
		Action: "/posts",
		Post:   domain.Post{Visibility: domain.VisibilityFamily},
	})
}

func (h *Handlers) CreatePost(w http.ResponseWriter, r *http.Request, user domain.User) {
	if err := r.ParseForm(); err != nil {
		h.render(w, http.StatusBadRequest, "editor.html", pageData{Title: "Nuevo post", User: &user, Action: "/posts", Error: "No se pudo leer el formulario."})
		return
	}
	post, err := h.posts.Create(r.Context(), user, services.CreatePostInput{
		AuthorID:     parseAuthorID(r.FormValue("author_id")),
		Title:        r.FormValue("title"),
		BodyMarkdown: r.FormValue("body"),
		Visibility:   r.FormValue("visibility"),
		Tags:         r.FormValue("tags"),
	})
	if err != nil {
		h.render(w, http.StatusBadRequest, "editor.html", pageData{
			Title:     "Nuevo post",
			User:      &user,
			Action:    "/posts",
			Error:     "Revisa el título, el contenido y la visibilidad.",
			TagsValue: r.FormValue("tags"),
			Post: domain.Post{
				Title:        r.FormValue("title"),
				BodyMarkdown: r.FormValue("body"),
				Visibility:   domain.Visibility(r.FormValue("visibility")),
			},
		})
		return
	}
	http.Redirect(w, r, "/posts/"+post.Slug, http.StatusSeeOther)
}

func (h *Handlers) ShowPost(w http.ResponseWriter, r *http.Request, user domain.User) {
	post, err := h.posts.GetBySlug(r.Context(), user, r.PathValue("slug"))
	if err != nil {
		h.notFound(w, user)
		return
	}
	html, err := h.renderer.Render(post.BodyMarkdown)
	if err != nil {
		h.render(w, http.StatusInternalServerError, "message.html", pageData{Title: "Error", User: &user, Heading: "Error", Message: "No se pudo mostrar el post."})
		return
	}
	h.render(w, http.StatusOK, "post.html", pageData{
		Title:    post.Title,
		User:     &user,
		Post:     post,
		BodyHTML: template.HTML(html),
		CanEdit:  post.AuthorID == user.ID,
	})
}

func (h *Handlers) EditPostForm(w http.ResponseWriter, r *http.Request, user domain.User) {
	post, err := h.posts.GetBySlug(r.Context(), user, r.PathValue("slug"))
	if err != nil {
		h.notFound(w, user)
		return
	}
	if post.AuthorID != user.ID {
		h.render(w, http.StatusForbidden, "message.html", pageData{Title: "No permitido", User: &user, Heading: "No permitido", Message: "Solo el autor puede editar este post."})
		return
	}
	h.render(w, http.StatusOK, "editor.html", pageData{
		Title:     "Editar post",
		User:      &user,
		Post:      post,
		Action:    "/posts/" + post.Slug,
		TagsValue: strings.Join(post.Tags, ", "),
	})
}

func (h *Handlers) UpdatePost(w http.ResponseWriter, r *http.Request, user domain.User) {
	if err := r.ParseForm(); err != nil {
		h.notFound(w, user)
		return
	}
	post, err := h.posts.Update(r.Context(), user, r.PathValue("slug"), services.UpdatePostInput{
		Title:        r.FormValue("title"),
		BodyMarkdown: r.FormValue("body"),
		Visibility:   r.FormValue("visibility"),
		Tags:         r.FormValue("tags"),
	})
	if errors.Is(err, domain.ErrNotFound) {
		h.notFound(w, user)
		return
	}
	if errors.Is(err, domain.ErrForbidden) {
		h.render(w, http.StatusForbidden, "message.html", pageData{Title: "No permitido", User: &user, Heading: "No permitido", Message: "Solo el autor puede editar este post."})
		return
	}
	if err != nil {
		h.render(w, http.StatusBadRequest, "message.html", pageData{Title: "Error", User: &user, Heading: "Error", Message: "No se pudo guardar el post."})
		return
	}
	http.Redirect(w, r, "/posts/"+post.Slug, http.StatusSeeOther)
}

func (h *Handlers) ConfirmDeletePost(w http.ResponseWriter, r *http.Request, user domain.User) {
	post, err := h.posts.GetBySlug(r.Context(), user, r.PathValue("slug"))
	if err != nil {
		h.notFound(w, user)
		return
	}
	if post.AuthorID != user.ID {
		h.render(w, http.StatusForbidden, "message.html", pageData{Title: "No permitido", User: &user, Heading: "No permitido", Message: "Solo el autor puede borrar este post."})
		return
	}
	h.render(w, http.StatusOK, "delete.html", pageData{
		Title: "Borrar post",
		User:  &user,
		Post:  post,
	})
}

func (h *Handlers) DeletePost(w http.ResponseWriter, r *http.Request, user domain.User) {
	err := h.posts.Delete(r.Context(), user, r.PathValue("slug"))
	if errors.Is(err, domain.ErrNotFound) {
		h.notFound(w, user)
		return
	}
	if errors.Is(err, domain.ErrForbidden) {
		h.render(w, http.StatusForbidden, "message.html", pageData{Title: "No permitido", User: &user, Heading: "No permitido", Message: "Solo el autor puede borrar este post."})
		return
	}
	if err != nil {
		h.render(w, http.StatusInternalServerError, "message.html", pageData{Title: "Error", User: &user, Heading: "Error", Message: "No se pudo borrar el post."})
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (h *Handlers) ShowTag(w http.ResponseWriter, r *http.Request, user domain.User) {
	name := domain.NormalizeTag(r.PathValue("name"))
	posts, err := h.posts.ListByTag(r.Context(), user, r.PathValue("name"))
	if err != nil {
		h.notFound(w, user)
		return
	}
	h.render(w, http.StatusOK, "tag.html", pageData{
		Title:   "Posts con #" + name,
		User:    &user,
		Heading: "Posts con #" + name,
		Posts:   posts,
	})
}

func (h *Handlers) notFound(w http.ResponseWriter, user domain.User) {
	h.render(w, http.StatusNotFound, "message.html", pageData{
		Title:   "No encontrado",
		User:    &user,
		Heading: "No encontrado",
		Message: "No hay ningún post visible con esa dirección.",
	})
}

func parseAuthorID(value string) int64 {
	_ = strings.TrimSpace(value)
	return 0
}
