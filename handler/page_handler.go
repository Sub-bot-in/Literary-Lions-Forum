package handler

import (
	"forum/middleware"
	"forum/models"
	"forum/templates"
	"net/http"
)

type headerData struct {
	IsLoggedIn bool
	Username   string
}

func headerFromRequest(r *http.Request) headerData {
	user, loggedIn := r.Context().Value(middleware.AuthUserKey).(models.AuthUser)
	return headerData{IsLoggedIn: loggedIn, Username: user.Username}
}

func (h *PageHandler) LoginPage(w http.ResponseWriter, r *http.Request) error {
	return renderPage(w, h.renderer, "login", headerFromRequest(r))
}

func (h *PageHandler) RegisterPage(w http.ResponseWriter, r *http.Request) error {
	return renderPage(w, h.renderer, "register", headerFromRequest(r))
}

func renderPage(w http.ResponseWriter, renderer *templates.Renderer, page string, data any) error {
	body, err := renderer.Render(page, data)
	if err != nil {
		return err
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, err = w.Write(body)
	return err
}
