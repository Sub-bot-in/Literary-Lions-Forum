package middleware

import (
	"context"
	"errors"
	m "forum/models"
	"forum/service"
	"net/http"
)

func AuthMiddleware(s *service.SessionService, next http.Handler) http.Handler {

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("session_id")
		if err != nil {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		session, err := s.FindSessionByID(cookie.Value, r.Context())
		if err != nil {
			switch {
			case errors.Is(err, m.ErrSessionNotFound),
				errors.Is(err, m.ErrSessionExpired):

				http.Error(w, "unauthorized", http.StatusUnauthorized)

			default:
				http.Error(w, "internal server error", http.StatusInternalServerError)
			}

			return
		}

		ctx := context.WithValue(r.Context(), "userID", session.UserID)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
