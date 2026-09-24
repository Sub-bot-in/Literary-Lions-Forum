package handler

import (
	"forum/service"
	"html/template"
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

type PostHandler struct {
	service  *service.PostService
	template *template.Template
}

func NewPostHandler(postService *service.PostService, tmpl *template.Template) *PostHandler {
	return &PostHandler{
		service:  postService,
		template: tmpl,
	}
}
