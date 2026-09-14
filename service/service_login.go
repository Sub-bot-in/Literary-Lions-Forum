package service

import (
	"context"
	m "forum/models"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

func (s *UserService) Login(login, password string, ctx context.Context) (m.User, error) {

	login = strings.TrimSpace(login)
	if login == "" || password == "" {
		return m.User{}, m.ErrInvalidInput
	}

	var user m.User
	var err error

	if strings.Contains(login, "@") {
		user, err = s.repo.FindUserByEmail(login, ctx)
	} else {
		user, err = s.repo.FindUserByUsername(login, ctx)

	}

	if err != nil {
		return m.User{}, m.ErrInvalidCredentials
	}

	err = bcrypt.CompareHashAndPassword(
		[]byte(user.PasswordHash),
		[]byte(password),
	)

	if err != nil {
		return m.User{}, m.ErrInvalidCredentials
	}

	return user, nil
}
