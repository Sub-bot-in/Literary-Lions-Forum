package models

import "time"

type ForumPageData struct {
	IsLoggedIn bool
	Username   string
	Posts      []PostView
	Categories []Category
	Pagination PaginationData
}

type PostSort string

const (
	SortNewest PostSort = "newest"
	SortOldest PostSort = "oldest"
	SortLikes  PostSort = "likes"
)

type CategoryPageData struct {
	IsLoggedIn bool
	Username   string
	Category   Category
	Posts      []PostView
	Sort       PostSort
	Pagination PaginationData
}

type SearchQuery struct {
	Terms []string
	Exact bool
}

type SearchPageData struct {
	IsLoggedIn bool
	Username   string
	Query      string
	Exact      bool
	Searched   bool
	Posts      []PostView
	Sort       PostSort
	Pagination PaginationData
}

type PaginationData struct {
	Page        int
	HasPrevious bool
	HasNext     bool
	PreviousURL string
	NextURL     string
}

type User struct {
	ID           int
	Email        string
	Username     string
	PasswordHash string
}

type UserRegisterInput struct {
	Email    string `json:"email"`
	Username string `json:"username"`
	Password string `json:"password"`
}

type AuthUser struct {
	ID       int
	Username string
}

type LoginInput struct {
	Email    string `json:"login"`
	Password string `json:"password"`
}

type UserResponse struct {
	ID       int    `json:"id"`
	Email    string `json:"email"`
	Username string `json:"username"`
}

type Post struct {
	ID        int
	UserID    int
	Title     string
	Content   string
	CreatedAt time.Time
	Likes     int
	Dislikes  int
}

type CreatePostInput struct {
	Title         string
	Content       string
	CategoriesIDs []int
}

type PostView struct {
	ID            int
	Title         string
	Content       string
	Username      string
	CreatedAt     time.Time
	CommentsCount int
	Categories    []Category
	Reactions     ReactionControls
}

type Comment struct {
	ID        int
	UserID    int
	PostID    int
	Content   string
	CreatedAt time.Time
	Likes     int
	Dislikes  int
}

type CommentView struct {
	CommentID int
	Username  string
	Content   string
	CreatedAt time.Time
	Reactions ReactionControls
}

type ReactionSummary struct {
	Likes        int
	Dislikes     int
	UserReaction int
}

type ReactionControls struct {
	Summary    ReactionSummary
	IsLoggedIn bool
	IsPost     bool
	TargetID   int
	ReturnTo   string
}

type Category struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type Session struct {
	ID        string
	UserID    int
	ExpiresAt time.Time
}

type PostReaction struct {
	UserID int
	PostID int
	Value  int
}

type CommentReaction struct {
	UserID    int
	CommentID int
	Value     int
}

type PostPageData struct {
	IsLoggedIn bool
	Username   string
	Post       PostView
	Comments   []CommentView
}

type ProfilePageData struct {
	IsLoggedIn    bool
	Username      string
	Email         string
	Success       string
	Error         string
	InputUsername string
}
