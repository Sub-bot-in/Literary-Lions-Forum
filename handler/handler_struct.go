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
	commentService  *service.CommentService
	reactionService *service.ReactionService
	template        *template.Template
}

type CategoryHandler struct {
	service     *service.CategoryService
	postService *service.PostService
	template    *template.Template
}

func NewPostHandler(postService *service.PostService, categoryService *service.CategoryService, commentService *service.CommentService, reactionService *service.ReactionService, tmpl *template.Template) *PostHandler {
	return &PostHandler{
		service:         postService,
		categoryService: categoryService,
		commentService:  commentService,
		reactionService: reactionService,
		template:        tmpl,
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
