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
	service         *service.PostService
	categoryService *service.CategoryService
	template        *template.Template
}

type CategoryHandler struct {
	service *service.CategoryService
}

func NewPostHandler(postService *service.PostService, categoryService *service.CategoryService, tmpl *template.Template) *PostHandler {
	return &PostHandler{
		service:         postService,
		categoryService: categoryService,
		template:        tmpl,
	}
}

func NewCategoryHandler(categoryService *service.CategoryService) *CategoryHandler {
	return &CategoryHandler{service: categoryService}
}
