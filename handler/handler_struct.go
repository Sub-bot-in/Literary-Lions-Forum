package handler

import (
	"forum/service"
	"forum/templates"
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
	renderer        *templates.Renderer
}

type CategoryHandler struct {
	service     *service.CategoryService
	postService *service.PostService
	renderer    *templates.Renderer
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
