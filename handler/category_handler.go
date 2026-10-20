package handler

import (
	"encoding/json"
	"forum/helper"
	"forum/middleware"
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
	categoryID, err := parseCategoryID(r)
	if err != nil {
		return err
	}
	page, size, err := helper.GetPaginationParams(r)
	if err != nil {
		return m.ErrInvalidInput
	}
	category, posts, hasNext, err := h.postService.GetPostsByCategory(categoryID, page, size, r.Context())
	if err != nil {
		return err
	}

	user, loggedIn := r.Context().Value(middleware.AuthUserKey).(m.AuthUser)
	data := m.CategoryPageData{
		IsLoggedIn: loggedIn,
		Category:   category,
		Posts:      posts,
		Pagination: helper.NewPaginationData("/categories/"+strconv.Itoa(categoryID), page, size, hasNext),
	}
	if loggedIn {
		data.Username = user.Username
	}
	return h.template.ExecuteTemplate(w, "category", data)
}

func (h *CategoryHandler) GetJSONByID(w http.ResponseWriter, r *http.Request) error {
	id, err := parseCategoryID(r)
	if err != nil {
		return err
	}
	category, err := h.service.GetByID(id, r.Context())
	if err != nil {
		return err
	}
	return writeCategoryJSON(w, http.StatusOK, category)
}

func parseCategoryID(r *http.Request) (int, error) {
	id, err := strconv.Atoi(r.PathValue("categoryID"))
	if err != nil || id < 1 {
		return 0, m.ErrInvalidInput
	}
	return id, nil
}

func writeCategoryJSON(w http.ResponseWriter, status int, value any) error {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	return json.NewEncoder(w).Encode(value)
}
