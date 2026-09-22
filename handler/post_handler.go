package handler

import (
	"encoding/json"
	"fmt"
	m "forum/models"
	"net/http"
)

func (h *PostHandler) CreatePost(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()

	var input m.CreatePostInput

	err := json.NewDecoder(r.Body).Decode(&input)
	if err != nil {
		return fmt.Errorf("%w: something is wrong with incoming data: %w", m.ErrInvalidInput, err)
	}

	userID, ok := ctx.Value("userID").(int)
	if !ok {
		return m.ErrUnauthorized
	}

	createdPost, err := h.service.CreatePost(userID, input, ctx)
	if err != nil {
		return err
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	return json.NewEncoder(w).Encode(createdPost)
}
