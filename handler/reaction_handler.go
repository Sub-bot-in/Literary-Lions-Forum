package handler

import (
	"forum/middleware"
	m "forum/models"
	"forum/service"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

func (h *ReactionHandler) Like(w http.ResponseWriter, r *http.Request) error {
	return h.react(w, r, service.Like)
}

func (h *ReactionHandler) Dislike(w http.ResponseWriter, r *http.Request) error {
	return h.react(w, r, service.Dislike)
}

func (h *ReactionHandler) Unreact(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()

	user, ok := ctx.Value(middleware.AuthUserKey).(m.AuthUser)
	if !ok {
		return m.ErrUnauthorized
	}

	postID, commentID, err := reactionTarget(r)
	if err != nil {
		return err
	}

	if postID != 0 {
		err = h.service.UnreactPost(user.ID, postID, ctx)
	} else {
		err = h.service.UnreactComment(user.ID, commentID, ctx)
	}
	if err != nil {
		return err
	}

	redirectBack(w, r, postID, commentID)
	return nil
}

func (h *ReactionHandler) react(w http.ResponseWriter, r *http.Request, value int) error {
	ctx := r.Context()

	user, ok := ctx.Value(middleware.AuthUserKey).(m.AuthUser)
	if !ok {
		return m.ErrUnauthorized
	}

	postID, commentID, err := reactionTarget(r)
	if err != nil {
		return err
	}

	if postID != 0 {
		err = h.service.ReactToPost(user.ID, postID, value, ctx)
	} else {
		err = h.service.ReactToComment(user.ID, commentID, value, ctx)
	}
	if err != nil {
		return err
	}

	redirectBack(w, r, postID, commentID)
	return nil
}

func reactionTarget(r *http.Request) (int, int, error) {
	postID, err := formID(r, "post_id")
	if err != nil {
		return 0, 0, err
	}

	commentID, err := formID(r, "comment_id")
	if err != nil {
		return 0, 0, err
	}

	if (postID == 0) == (commentID == 0) {
		return 0, 0, m.ErrBadRequest
	}

	return postID, commentID, nil
}

func formID(r *http.Request, key string) (int, error) {
	value := r.FormValue(key)
	if value == "" {
		return 0, nil
	}

	id, err := strconv.Atoi(value)
	if err != nil || id <= 0 {
		return 0, m.ErrBadRequest
	}

	return id, nil
}

func redirectBack(w http.ResponseWriter, r *http.Request, postID, commentID int) {
	target := r.FormValue("return_to")
	if !isAllowedReturnTo(target) {
		target = "/forum"
		referer, err := url.Parse(r.Referer())
		if err == nil && referer.Host == r.Host {
			target = referer.RequestURI()
		}
	}

	anchor := "reaction-post-" + strconv.Itoa(postID)
	if commentID > 0 {
		anchor = "reaction-comment-" + strconv.Itoa(commentID)
	}

	http.Redirect(w, r, target+"#"+anchor, http.StatusSeeOther)
}

func isAllowedReturnTo(target string) bool {
	parsed, err := url.ParseRequestURI(target)
	if err != nil || parsed.IsAbs() || parsed.Host != "" || parsed.Fragment != "" {
		return false
	}

	if parsed.Path == "/forum" {
		return true
	}

	targetIDText := strings.TrimPrefix(parsed.Path, "/posts/")
	if targetIDText == parsed.Path {
		targetIDText = strings.TrimPrefix(parsed.Path, "/categories/")
	}
	if targetIDText == parsed.Path || strings.Contains(targetIDText, "/") {
		return false
	}
	targetID, err := strconv.Atoi(targetIDText)
	return err == nil && targetID > 0 && strconv.Itoa(targetID) == targetIDText
}
