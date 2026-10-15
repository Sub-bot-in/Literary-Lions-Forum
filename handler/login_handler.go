package handler

import (
	"encoding/json"
	"fmt"
	m "forum/models"
	"net/http"
)

func (h *UserHandler) Login(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()

	var login m.LoginInput

	err := json.NewDecoder(r.Body).Decode(&login)

	if err != nil {
		return fmt.Errorf("%w: invalid login data: %w", m.ErrInvalidInput, err)
	}

	user, err := h.service.Login(login.Email, login.Password, ctx)
	if err != nil {
		return err
	}
	response := m.UserResponse{
		ID:       user.ID,
		Email:    user.Email,
		Username: user.Username,
	}

	session, err := h.sessionService.CreateSession(user.ID, ctx)
	if err != nil {
		return err
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "session_id",
		Value:    session.ID,
		Expires:  session.ExpiresAt,
		HttpOnly: true,
		Path:     "/",
	})

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	return json.NewEncoder(w).Encode(response)
}

func (h *UserHandler) Logout(w http.ResponseWriter, r *http.Request) error {
	cookie, err := r.Cookie("session_id")
	if err == nil {
		if err := h.sessionService.DeleteSession(cookie.Value, r.Context()); err != nil {
			return err
		}
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "session_id",
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
	})
	http.Redirect(w, r, "/forum", http.StatusSeeOther)
	return nil
}
