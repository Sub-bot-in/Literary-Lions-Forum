package service

import (
	"context"
	"errors"
	"fmt"
	m "forum/models"
	"net/mail"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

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

	err := s.ValidateRegistration(user, ctx)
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

func (s *UserService) ValidateRegistration(user m.UserRegisterInput, ctx context.Context) error {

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

    if len(user.Password) > 64 {
		return fmt.Errorf("%w: password must be less than 64 characters", m.ErrBadRequest)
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

func (s *UserService) FindUserByID(id int, ctx context.Context) (m.User, error) {
	return s.repo.FindUserByID(id, ctx)
}

func (s *UserService) UpdateUser(id int, email, username string, ctx context.Context) error {
	email = strings.TrimSpace(email)
	username = strings.TrimSpace(username)

	if email == "" || username == "" {
		return fmt.Errorf("%w: email and username cannot be empty", m.ErrBadRequest)
	}

	_, err := mail.ParseAddress(email)
	if err != nil {
		return fmt.Errorf("%w: invalid email", m.ErrBadRequest)
	}

	if len(username) < 3 || len(username) > 30 {
		return fmt.Errorf("%w: username must be between 3 and 30 characters", m.ErrBadRequest)
	}

	existingUser, err := s.repo.FindUserByEmail(email, ctx)

	if err == nil && existingUser.ID != id {
		return fmt.Errorf("%w: email is already in use", m.ErrBadRequest)
	}

	if err != nil && !errors.Is(err, m.ErrUserNotFound) {
		return err
	}

	existingUser, err = s.repo.FindUserByUsername(username, ctx)

	if err == nil && existingUser.ID != id {
		return fmt.Errorf("%w: username is already in use", m.ErrBadRequest)
	}

	if err != nil && !errors.Is(err, m.ErrUserNotFound) {
		return err
	}

	return s.repo.UpdateUser(id, email, username, ctx)
}

func (s *UserService) ChangePassword(
	id int,
	currentPassword, newPassword, confirmPassword string,
	ctx context.Context,
) error {

	if currentPassword == "" || newPassword == "" || confirmPassword == "" {
		return fmt.Errorf("%w: all password fields are required", m.ErrBadRequest)
	}

	user, err := s.repo.FindUserByID(id, ctx)
	if err != nil {
		return err
	}

	err = bcrypt.CompareHashAndPassword(
		[]byte(user.PasswordHash),
		[]byte(currentPassword),
	)
	if err != nil {
		return fmt.Errorf("%w: current password is incorrect", m.ErrBadRequest)
	}

    if currentPassword == newPassword {
        return fmt.Errorf("%w: new password must be different from the current password", m.ErrBadRequest)
    }

	if len(newPassword) < 8 {
		return fmt.Errorf("%w: password must be at least 8 characters", m.ErrBadRequest)
	}

	if newPassword != confirmPassword {
		return fmt.Errorf("%w: new passwords do not match", m.ErrBadRequest)
	}

	passwordHash, err := HashPassword(newPassword)
	if err != nil {
		return fmt.Errorf("%w: failed to hash password: %w", m.ErrInternalIssue, err)
	}

	return s.repo.UpdatePassword(id, passwordHash, ctx)
}
