package middleware

import (
	"context"
	"errors"
	m "forum/models"
	"forum/service"
	"net/http"
)

type contextKey string

const AuthUserKey contextKey = "authUser"

func AuthMiddleware(s *service.SessionService, next http.Handler) http.Handler {

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("session_id")
		if err != nil {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		user, err := s.FindUserBySessionID(cookie.Value, r.Context())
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

		ctx := context.WithValue(r.Context(), AuthUserKey, user)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func OptionalAuthMiddleware(s *service.SessionService, next http.Handler) http.Handler {

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		cookie, err := r.Cookie("session_id")
		if err != nil {
			next.ServeHTTP(w, r)
			return
		}

		user, err := s.FindUserBySessionID(
			cookie.Value,
			r.Context(),
		)
		if err != nil {
			// no valid session → assume the user is not logged in
			if errors.Is(err, m.ErrSessionNotFound) ||
				errors.Is(err, m.ErrSessionExpired) {
				next.ServeHTTP(w, r)
				return
			}

			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}

		ctx := context.WithValue(r.Context(), AuthUserKey, user)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
