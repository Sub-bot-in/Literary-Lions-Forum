package service

import (
	"context"
	"fmt"
	m "forum/models"
	"strings"
	"unicode/utf8"
)

const maxCommentLength = 3000

func (s *CommentService) CreateComment(userID, postID int, content string, ctx context.Context) (m.Comment, error) {
	content = strings.TrimSpace(content)

	if content == "" || utf8.RuneCountInString(content) > maxCommentLength {
		return m.Comment{}, m.ErrInvalidInput
	}

	if _, err := s.postRepo.GetPostByID(postID, ctx); err != nil {
		return m.Comment{}, fmt.Errorf("%w: cannot add comment to post %d", err, postID)
	}

	comment := m.Comment{
		UserID:  userID,
		PostID:  postID,
		Content: content,
	}

	return s.repo.CreateComment(comment, ctx)
}

func (s *CommentService) GetCommentsByPostID(postID, userID int, ctx context.Context) ([]m.CommentView, error) {
	return s.repo.GetCommentsByPostID(postID, userID, ctx)
}
