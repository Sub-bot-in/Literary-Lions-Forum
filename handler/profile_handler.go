package handler

import (
	"errors"
	"forum/middleware"
	m "forum/models"
	"net/http"
)

func (h *UserHandler) ProfilePage(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()

	authUser, ok := ctx.Value(middleware.AuthUserKey).(m.AuthUser)
	if !ok {
		return m.ErrUnauthorized
	}

	user, err := h.service.FindUserByID(authUser.ID, ctx)
	if err != nil {
		return err
	}

	data := m.ProfilePageData{
		IsLoggedIn:    true,
		Username:      user.Username,
		InputUsername: user.Username,
		Email:         user.Email,
		Success:       r.URL.Query().Get("success"),
	}

	return renderPage(w, h.renderer, "profile_page", data)
}

func (h *UserHandler) UpdateProfile(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()

	user, ok := ctx.Value(middleware.AuthUserKey).(m.AuthUser)
	if !ok {
		return m.ErrUnauthorized
	}

	email := r.FormValue("email")
	username := r.FormValue("username")

	err := h.service.UpdateUser(user.ID, email, username, ctx)
	if err != nil {
		if !errors.Is(err, m.ErrBadRequest) {
			return err
		}

		currentUser, getErr := h.service.FindUserByID(user.ID, ctx)
		if getErr != nil {
			return getErr
		}

		data := m.ProfilePageData{
			IsLoggedIn:    true,
			Username:      currentUser.Username,
			Email:         email,
			InputUsername: username,
			Error:         err.Error(),
		}

		w.WriteHeader(http.StatusBadRequest)
		return renderPage(w, h.renderer, "profile_page", data)
	}

	http.Redirect(w, r, "/profile?success=1", http.StatusSeeOther)
	return nil
}

func (h *UserHandler) ChangePassword(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()

	user, ok := ctx.Value(middleware.AuthUserKey).(m.AuthUser)
	if !ok {
		return m.ErrUnauthorized
	}

	currentPassword := r.FormValue("current_password")
	newPassword := r.FormValue("new_password")
	confirmPassword := r.FormValue("confirm_password")

	err := h.service.ChangePassword(
		user.ID,
		currentPassword,
		newPassword,
		confirmPassword,
		ctx,
	)

	if err != nil {
		if !errors.Is(err, m.ErrBadRequest) {
			return err
		}

		currentUser, getErr := h.service.FindUserByID(user.ID, ctx)
		if getErr != nil {
			return getErr
		}

		data := m.ProfilePageData{
			IsLoggedIn: true,
			Username:   currentUser.Username,
			Email:      currentUser.Email,
			Error:      err.Error(),
		}

		w.WriteHeader(http.StatusBadRequest)
		return renderPage(w, h.renderer, "profile_page", data)
	}

	http.Redirect(w, r, "/profile?success=password", http.StatusSeeOther)
	return nil
}
