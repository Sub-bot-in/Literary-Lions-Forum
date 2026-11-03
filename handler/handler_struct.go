package handler

import (
	"forum/service"
	"forum/templates"
)

type UserHandler struct {
	service        *service.UserService
	sessionService *service.SessionService
	renderer       *templates.Renderer
}

func NewUserHandler(userService *service.UserService, sessionService *service.SessionService, renderer *templates.Renderer) *UserHandler {
	return &UserHandler{
		service:        userService,
		sessionService: sessionService,
		renderer:       renderer,
	}
}

type PostHandler struct {
	service         *service.PostService
	categoryService *service.CategoryService
	commentService  *service.CommentService
	reactionService *service.ReactionService
	renderer        *templates.Renderer
}

type CategoryHandler struct {
	service     *service.CategoryService
	postService *service.PostService
	renderer    *templates.Renderer
}

type PageHandler struct {
	renderer *templates.Renderer
}

func NewPageHandler(renderer *templates.Renderer) *PageHandler {
	return &PageHandler{renderer: renderer}
}

func NewPostHandler(postService *service.PostService, categoryService *service.CategoryService, commentService *service.CommentService, reactionService *service.ReactionService, renderer *templates.Renderer) *PostHandler {
	return &PostHandler{
		service:         postService,
		categoryService: categoryService,
		commentService:  commentService,
		reactionService: reactionService,
		renderer:        renderer,
	}
}

func NewCategoryHandler(categoryService *service.CategoryService, postService *service.PostService, renderer *templates.Renderer) *CategoryHandler {
	return &CategoryHandler{
		service:     categoryService,
		postService: postService,
		renderer:    renderer,
	}
}

type ReactionHandler struct {
	service *service.ReactionService
}

func NewReactionHandler(reactionService *service.ReactionService) *ReactionHandler {
	return &ReactionHandler{service: reactionService}
}
