package handler

import (
	"forum/middleware"
	m "forum/models"
	"net/http"
)

func (h *PostHandler) CreatePost(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()

	input := m.CreatePostInput{
		Title:   r.FormValue("title"),
		Content: r.FormValue("content"),
	}

	user, ok := ctx.Value(middleware.AuthUserKey).(m.AuthUser)
	if !ok {
		return m.ErrUnauthorized
	}

	_, err := h.service.CreatePost(user.ID, input, ctx)
	if err != nil {
		return err
	}

	http.Redirect(w, r, "/forum", http.StatusSeeOther)
	return nil
}

func (h *PostHandler) GetAllPosts(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()

	posts, err := h.service.GetAllPosts(1, 10, ctx)
	if err != nil {
		return err
	}

	user, loggedIn := ctx.Value(middleware.AuthUserKey).(m.AuthUser)

	data := m.ForumPageData{
		IsLoggedIn: loggedIn,
		Posts:      posts,
	}

	if loggedIn {
		data.Username = user.Username
	}

	return h.template.ExecuteTemplate(w, "index.html", data)
}
