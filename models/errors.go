package models

import (
	"errors"
)

type AppError struct {
	Status  int
	Message string
	Err     error
}

var (
	ErrUserNotFound       = errors.New("user not found")
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrInternalIssue      = errors.New("error during program execution")
	ErrBadRequest         = errors.New("failed to process request")
	ErrInvalidInput       = errors.New("invalid input")
	ErrInvalidEmail       = errors.New("invalid email")
	ErrInvalidPassword    = errors.New("invalid password")
)
