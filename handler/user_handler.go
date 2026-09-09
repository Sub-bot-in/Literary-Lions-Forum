package handler

import (
	"encoding/json"
	"fmt"
	m "forum/models"
	"net/http"
)

func (h *UserHandler) CreateAccount(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()

	var user m.UserRegisterInput

	err := json.NewDecoder(r.Body).Decode(&user)

	if err != nil {
		return fmt.Errorf("%w: something is wrong with incoming data: %w", m.ErrInvalidInput, err)
	}

	createdUser, err := h.service.CreateUser(user, ctx)
	if err != nil {
		return err
	}

	response := m.UserResponse{
		ID:       createdUser.ID,
		Email:    createdUser.Email,
		Username: createdUser.Username,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	return json.NewEncoder(w).Encode(response)
}
