package handler

import (
	"encoding/json"
	m "forum/models"
	"net/http"
	"strconv"
)

func (h *CategoryHandler) GetAll(w http.ResponseWriter, r *http.Request) error {
	categories, err := h.service.GetAll(r.Context())
	if err != nil {
		return err
	}
	return writeCategoryJSON(w, http.StatusOK, categories)
}

func (h *CategoryHandler) GetByID(w http.ResponseWriter, r *http.Request) error {
	id, err := strconv.Atoi(r.PathValue("categoryID"))
	if err != nil || id < 1 {
		return m.ErrInvalidInput
	}
	category, err := h.service.GetByID(id, r.Context())
	if err != nil {
		return err
	}
	return writeCategoryJSON(w, http.StatusOK, category)
}

func writeCategoryJSON(w http.ResponseWriter, status int, value any) error {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	return json.NewEncoder(w).Encode(value)
}
