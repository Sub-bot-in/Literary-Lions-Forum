package handler

import (
	"errors"
	m "forum/models"
	"net/http"
)

type AppHandler func(http.ResponseWriter, *http.Request) error

func GlobalErrorHandler(h AppHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := h(w, r); err != nil {
			HandleError(w, err)
		}
	}
}

func HandleError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, m.ErrUserNotFound):
		http.Error(w, "user not found", http.StatusNotFound)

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
