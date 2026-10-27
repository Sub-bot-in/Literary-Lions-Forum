package handler

import (
	"errors"
	m "forum/models"
	"html/template"
	"log"
	"net/http"
	"strconv"
)

type AppHandler func(http.ResponseWriter, *http.Request) error

func GlobalErrorHandler(h AppHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := h(w, r); err != nil {
			log.Println("HANDLER ERROR:", err)
			HandleError(w, err)
		}
	}
}

func HandleError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, m.ErrUserNotFound):
		http.Error(w, "user not found", http.StatusNotFound)

	case errors.Is(err, m.ErrCategoryNotFound):
		http.Error(w, "category not found", http.StatusNotFound)

	case errors.Is(err, m.ErrPostNotFound):
		http.Error(w, "post not found", http.StatusNotFound)

	case errors.Is(err, m.ErrCommentNotFound):
		http.Error(w, "comment not found", http.StatusNotFound)

	case errors.Is(err, m.ErrInvalidCredentials):
		http.Error(w, "invalid email or password", http.StatusUnauthorized)

	case errors.Is(err, m.ErrInternalIssue):
		http.Error(w, "internal server error", http.StatusInternalServerError)

	case errors.Is(err, m.ErrInvalidInput):
		http.Error(w, "invalid input", http.StatusBadRequest)

	case errors.Is(err, m.ErrBadRequest):
		http.Error(w, err.Error(), http.StatusBadRequest)

	case errors.Is(err, m.ErrUnauthorized):
		http.Error(w, err.Error(), http.StatusUnauthorized)

	default:
		http.Error(w, "internal server error", http.StatusInternalServerError)
	}
}

// TODO:Mb too much and should be restructurized
type ErrorData struct {
	Code    int
	Title   string
	Message string
}

func ErrorHandler(w http.ResponseWriter, r *http.Request) {
	code, err := strconv.Atoi(r.URL.Query().Get("code"))

	if err != nil || code < 400 || code > 599 {
		code = http.StatusInternalServerError
	}

	data := ErrorData{
		Code:    code,
		Title:   http.StatusText(code),
		Message: "Something went wrong.",
	}

	tmpl, err := template.ParseFiles("templates/login.html",
		"templates/error.html")
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	if err := tmpl.ExecuteTemplate(w, "error", data); err != nil {
		return
	}
}

func RedirectToError(
	w http.ResponseWriter,
	r *http.Request,
	code int,
) {
	url := "/error?code=" + strconv.Itoa(code)

	http.Redirect(
		w,
		r,
		url,
		http.StatusSeeOther,
	)
}
