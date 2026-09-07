package models

import "time"

type User struct {
	ID           int
	Email        string
	Username     string
	PasswordHash string
}

type Post struct {
	ID        int
	UserID    int
	Title     string
	Content   string
	CreatedAt time.Time
}

type Comment struct {
	ID        int
	UserID    int
	PostID    int
	Content   string
	CreatedAt time.Time
}

type Category struct {
	ID   int
	Name string
}
