package handler

import (
	"forum/service"
)

type UserHandler struct {
	service        *service.UserService
	sessionService *service.SessionService
}

func NewUserHandler(userService *service.UserService, sessionService *service.SessionService) *UserHandler {
	return &UserHandler{
		service:        userService,
		sessionService: sessionService,
	}
}
