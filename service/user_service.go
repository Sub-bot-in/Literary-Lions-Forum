package service

import (
	"context"
	"errors"
	"fmt"
	m "forum/models"
	r "forum/repository"

	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	repo r.UserRepository
}

func HashPassword(password string) (string, error) {
	hashedPassword, err := bcrypt.GenerateFromPassword(
		[]byte(password),
		bcrypt.DefaultCost,
	)
	if err != nil {
		return "", err
	}

	return string(hashedPassword), nil
}

func (s *UserService) CreateUser(user m.UserRegisterInput, ctx context.Context) (m.User, error) {

	_, err := s.repo.FindUserByEmail(user.Email, ctx)

	if err == nil {
		return m.User{}, fmt.Errorf("%w: this email already has been used before", m.ErrBadRequest)
	}

	if !errors.Is(err, m.ErrUserNotFound) {
		return m.User{}, err
	}

	_, err = s.repo.FindUserByUsername(user.Username, ctx)

	if err == nil {
		return m.User{}, fmt.Errorf("%w: this username already exists", m.ErrBadRequest)
	}

	if !errors.Is(err, m.ErrUserNotFound) {
		return m.User{}, err
	}

	passHashed, err := HashPassword(user.Password)
	if err != nil {
		return m.User{}, err
	}

	createdUser, err := s.repo.CreateUser(user.Email, user.Username, passHashed, ctx)
	if err != nil {
		return m.User{}, err
	}

	return createdUser, nil
}
