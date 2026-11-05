package models

import (
	"errors"
)

var (
	ErrUserNotFound       = errors.New("user not found")
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrInternalIssue      = errors.New("error during program execution")
	ErrBadRequest         = errors.New("failed to process request")
	ErrInvalidInput       = errors.New("invalid input")
	ErrSessionNotFound    = errors.New("session not found")
	ErrSessionExpired     = errors.New("session is expired")
	ErrUnauthorized       = errors.New("user is unauthorized")
	ErrCategoryNotFound   = errors.New("category not found")
	ErrPostNotFound       = errors.New("post not found")
	ErrCommentNotFound    = errors.New("comment not found")
	ErrPageNotFound       = errors.New("page not found")
	ErrMethodNotAllowed   = errors.New("method not allowed")
	ErrForbidden          = errors.New("forbidden")
)
