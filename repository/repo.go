package repository

import (
	"context"
	"database/sql"
	m "forum/models"
	"time"
)

type userRepository struct {
	db *sql.DB
}

type sessionRepository struct {
	db *sql.DB
}

type postRepository struct {
	db *sql.DB
}

type categoryRepository struct {
	db *sql.DB
}

type commentsRepository struct {
	db *sql.DB
}

type reactionsRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) UserRepository {
	return userRepository{db: db}
}

func NewSessionRepository(db *sql.DB) SessionRepository {
	return sessionRepository{db: db}
}

func NewPostRepository(db *sql.DB) PostRepository {
	return postRepository{db: db}
}

func NewCategoryRepository(db *sql.DB) CategoryRepository {
	return categoryRepository{db: db}
}

func NewCommentsRepository(db *sql.DB) CommentsRepository {
	return commentsRepository{db: db}
}

func NewReactionsRepository(db *sql.DB) ReactionsRepository {
	return reactionsRepository{db: db}
}

type UserRepository interface {
	CreateUser(string, string, string, context.Context) (m.User, error)
	FindUserByUsername(string, context.Context) (m.User, error)
	FindUserByEmail(string, context.Context) (m.User, error)
	FindUserByID(id int, ctx context.Context) (m.User, error)
	UpdateUser(id int, email, username string, ctx context.Context) error
	UpdatePassword(id int, passwordHash string, ctx context.Context) error
}

type SessionRepository interface {
	CreateSession(m.Session, context.Context) (m.Session, error)
	FindSessionByID(string, context.Context) (m.Session, error)
	DeleteSession(string, context.Context) error
	FindUserBySession(string, time.Time, context.Context) (m.AuthUser, error)
}

type PostRepository interface {
	CreatePost(m.Post, []int, context.Context) (m.Post, error)
	GetAllPosts(int, int, int, context.Context) ([]m.PostView, error)
	GetPostsByCategory(int, int, int, int, m.PostSort, context.Context) ([]m.PostView, error)
	SearchPosts(m.SearchQuery, int, int, int, m.PostSort, context.Context) ([]m.PostView, error)

	GetCategoriesForPosts([]int, context.Context) (map[int][]m.Category, error)
	GetPostByID(int, context.Context) (m.PostView, error)
	// DeletePost(m.Post, context.Context) error
}

type CategoryRepository interface {
	GetAll(context.Context) ([]m.Category, error)
	FindByID(int, context.Context) (m.Category, error)
}

type CommentsRepository interface {
	CreateComment(m.Comment, context.Context) (m.Comment, error)
	GetCommentsByPostID(int, int, context.Context) ([]m.CommentView, error)
	GetCommentByID(int, context.Context) (m.Comment, error)
	// UpdateComment(int, int, string, context.Context) error  //comment ID, user ID, new text, context
	// DeleteComment(int, int, context.Context) error  //comment ID, user ID, context
}

type ReactionsRepository interface {
	GetPostReactionSummary(int, int, context.Context) (m.ReactionSummary, error)
	SetPostReaction(m.PostReaction, context.Context) error
	DeletePostReaction(int, int, context.Context) error
	SetCommentReaction(m.CommentReaction, context.Context) error
	DeleteCommentReaction(int, int, context.Context) error
}
