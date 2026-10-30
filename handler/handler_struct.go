package handler

import (
	"forum/service"
	"forum/templates"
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
	commentService  *service.CommentService
	reactionService *service.ReactionService
	template        *template.Template
	renderer        *templates.Renderer
}

type CategoryHandler struct {
	service     *service.CategoryService
	postService *service.PostService
	template    *template.Template
}

func NewPostHandler(postService *service.PostService, categoryService *service.CategoryService, commentService *service.CommentService, reactionService *service.ReactionService, tmpl *template.Template, renderer *templates.Renderer) *PostHandler {
	return &PostHandler{
		service:         postService,
		categoryService: categoryService,
		commentService:  commentService,
		reactionService: reactionService,
		template:        tmpl,
		renderer:        renderer,
	}
}

func NewCategoryHandler(categoryService *service.CategoryService, postService *service.PostService, tmpl *template.Template) *CategoryHandler {
	return &CategoryHandler{
		service:     categoryService,
		postService: postService,
		template:    tmpl,
	}
}

type ReactionHandler struct {
	service *service.ReactionService
}

func NewReactionHandler(reactionService *service.ReactionService) *ReactionHandler {
	return &ReactionHandler{service: reactionService}
}
