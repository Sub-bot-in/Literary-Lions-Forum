package service

import (
	"context"
	"errors"
	"fmt"
	m "forum/models"
	r "forum/repository"
	"net/mail"
	"strings"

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

	user.Email = strings.TrimSpace(user.Email)
	user.Username = strings.TrimSpace(user.Username)

	err := s.ValidateRegistation(user, ctx)
	if err != nil {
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

func (s *UserService) ValidateRegistation(user m.UserRegisterInput, ctx context.Context) error {

	if user.Email == "" {
		return fmt.Errorf("%w: email cannot be empty", m.ErrBadRequest)
	}

	if user.Username == "" {
		return fmt.Errorf("%w: username cannot be empty", m.ErrBadRequest)
	}

	if user.Password == "" {
		return fmt.Errorf("%w: password cannot be empty", m.ErrBadRequest)
	}

	_, err := mail.ParseAddress(user.Email)
	if err != nil {
		return fmt.Errorf("%w: invalid email", m.ErrBadRequest)
	}

	if len(user.Username) < 3 {
		return fmt.Errorf("%w: username is too short", m.ErrBadRequest)
	}

	if len(user.Username) > 30 {
		return fmt.Errorf("%w: username is too long", m.ErrBadRequest)
	}

	if len(user.Password) < 8 {
		return fmt.Errorf("%w: password must be at least 8 characters", m.ErrBadRequest)
	}

	_, err = s.repo.FindUserByEmail(user.Email, ctx)

	if err == nil {
		return fmt.Errorf("%w: this email already has been used before", m.ErrBadRequest)
	}

	if !errors.Is(err, m.ErrUserNotFound) {
		return err
	}

	_, err = s.repo.FindUserByUsername(user.Username, ctx)

	if err == nil {
		return fmt.Errorf("%w: this username already exists", m.ErrBadRequest)
	}

	if !errors.Is(err, m.ErrUserNotFound) {
		return err
	}

	return nil
}
