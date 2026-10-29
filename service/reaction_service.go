package service

import (
	"context"
	"fmt"
	m "forum/models"
)

const (
	Like    = 1
	Dislike = -1
)

func (s *ReactionService) GetPostReactionSummary(postID, userID int, ctx context.Context) (m.ReactionSummary, error) {
	return s.repo.GetPostReactionSummary(postID, userID, ctx)
}

func (s *ReactionService) ReactToPost(userID, postID, value int, ctx context.Context) error {
	if _, err := s.postRepo.GetPostByID(postID, ctx); err != nil {
		return fmt.Errorf("%w: cannot react to post %d", err, postID)
	}

	reaction := m.PostReaction{
		UserID: userID,
		PostID: postID,
		Value:  value,
	}

	return s.repo.SetPostReaction(reaction, ctx)
}

func (s *ReactionService) UnreactPost(userID, postID int, ctx context.Context) error {
	if _, err := s.postRepo.GetPostByID(postID, ctx); err != nil {
		return fmt.Errorf("%w: cannot unreact post %d", err, postID)
	}

	return s.repo.DeletePostReaction(userID, postID, ctx)
}

func (s *ReactionService) ReactToComment(userID, commentID, value int, ctx context.Context) error {
	if _, err := s.commentRepo.GetCommentByID(commentID, ctx); err != nil {
		return fmt.Errorf("%w: cannot react to comment %d", err, commentID)
	}

	reaction := m.CommentReaction{
		UserID:    userID,
		CommentID: commentID,
		Value:     value,
	}

	return s.repo.SetCommentReaction(reaction, ctx)
}

func (s *ReactionService) UnreactComment(userID, commentID int, ctx context.Context) error {
	if _, err := s.commentRepo.GetCommentByID(commentID, ctx); err != nil {
		return fmt.Errorf("%w: cannot unreact comment %d", err, commentID)
	}

	return s.repo.DeleteCommentReaction(userID, commentID, ctx)
}
