package service

import (
	"context"
	"errors"
	"fmt"
	m "forum/models"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

func (s *UserService) Login(login, password string, ctx context.Context) (m.User, error) {

	login = strings.TrimSpace(login)
	if login == "" || password == "" {
		return m.User{}, m.ErrInvalidInput
	}

	user, err := s.repo.FindUserByEmail(login, ctx)
	if errors.Is(err, m.ErrUserNotFound) {
		return m.User{}, m.ErrInvalidCredentials
	}
	if err != nil {
		return m.User{}, err
	}

	err = bcrypt.CompareHashAndPassword(
		[]byte(user.PasswordHash),
		[]byte(password),
	)
	if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
		return m.User{}, m.ErrInvalidCredentials
	}
	if err != nil {
		return m.User{}, fmt.Errorf("%w: failed to verify stored password hash: %w", m.ErrInternalIssue, err)
	}

	return user, nil
}
