package handler

import (
	"errors"
	m "forum/models"
	"forum/templates"
	"log"
	"net/http"
)

type AppHandler func(http.ResponseWriter, *http.Request) error

// TODO:Mb too much and should be restructurized
type ErrorData struct {
	IsLoggedIn bool
	Username   string
	Code       int
	Title      string
	Message    string
}

type ErrorHandler struct {
	renderer *templates.Renderer
}

func NewErrorHandler(renderer *templates.Renderer) *ErrorHandler {
	return &ErrorHandler{renderer: renderer}
}

func (e *ErrorHandler) Page(h AppHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := h(w, r); err != nil {
			e.RenderError(w, r, err)
		}
	}
}

func (e *ErrorHandler) RenderError(w http.ResponseWriter, r *http.Request, err error) {
	status, message := statusAndMessage(err)
	logServerError(status, err)

	header := headerFromRequest(r)
	data := ErrorData{
		IsLoggedIn: header.IsLoggedIn,
		Username:   header.Username,
		Code:       status,
		Title:      http.StatusText(status),
		Message:    message,
	}

	body, renderErr := e.renderer.Render("error", data)
	if renderErr != nil {
		log.Println("render error page:", renderErr)
		http.Error(w, message, status)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if _, writeErr := w.Write(body); writeErr != nil {
		log.Println("write error page:", writeErr)
	}
}

func PlainText(h AppHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := h(w, r); err != nil {
			status, message := statusAndMessage(err)
			logServerError(status, err)
			http.Error(w, message, status)
		}
	}
}

func NotFound(http.ResponseWriter, *http.Request) error {
	return m.ErrPageNotFound
}

func Forbidden(http.ResponseWriter, *http.Request) error {
	return m.ErrForbidden
}

func MethodNotAllowed(w http.ResponseWriter, _ *http.Request) error {
	w.Header().Set("Allow", "GET, HEAD")
	return m.ErrMethodNotAllowed
}

func statusAndMessage(err error) (int, string) {
	switch {
	case errors.Is(err, m.ErrPageNotFound):
		return http.StatusNotFound, "page not found"
	case errors.Is(err, m.ErrUserNotFound):
		return http.StatusNotFound, "user not found"
	case errors.Is(err, m.ErrCategoryNotFound):
		return http.StatusNotFound, "category not found"
	case errors.Is(err, m.ErrPostNotFound):
		return http.StatusNotFound, "post not found"
	case errors.Is(err, m.ErrCommentNotFound):
		return http.StatusNotFound, "comment not found"
	case errors.Is(err, m.ErrMethodNotAllowed):
		return http.StatusMethodNotAllowed, "method not allowed"
	case errors.Is(err, m.ErrForbidden):
		return http.StatusForbidden, "cross-origin request blocked"
	case errors.Is(err, m.ErrInvalidCredentials):
		return http.StatusUnauthorized, "invalid email or password"
	case errors.Is(err, m.ErrUnauthorized),
		errors.Is(err, m.ErrSessionNotFound),
		errors.Is(err, m.ErrSessionExpired):
		return http.StatusUnauthorized, "please log in to continue"
	case errors.Is(err, m.ErrInvalidInput):
		return http.StatusBadRequest, "invalid input"
	case errors.Is(err, m.ErrBadRequest):
		return http.StatusBadRequest, err.Error()
	default:
		return http.StatusInternalServerError, "internal server error"
	}
}

func logServerError(status int, err error) {
	if status >= http.StatusInternalServerError {
		log.Println("SERVER ERROR:", err)
	}
}
