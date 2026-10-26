package handler

import (
	"forum/helper"
	"forum/middleware"
	m "forum/models"
	"net/http"
	"strconv"
)

func (h *PostHandler) CreatePost(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()

	input := m.CreatePostInput{
		Title:   r.FormValue("title"),
		Content: r.FormValue("content"),
	}

	categoryValues := r.Form["category_id"]

	for _, value := range categoryValues {
		categoryID, err := strconv.Atoi(value)
		if err != nil {
			return m.ErrInvalidInput
		}
		input.CategoriesIDs = append(input.CategoriesIDs, categoryID)
	}

	user, ok := ctx.Value(middleware.AuthUserKey).(m.AuthUser)
	if !ok {
		return m.ErrUnauthorized
	}

	_, err := h.service.CreatePost(user.ID, input, ctx)
	if err != nil {
		return err
	}

	http.Redirect(w, r, "/forum", http.StatusSeeOther)
	return nil
}

func (h *PostHandler) GetAllPosts(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()

	page, size, err := helper.GetPaginationParams(r)
	if err != nil {
		return m.ErrInvalidInput
	}

	posts, hasNext, err := h.service.GetAllPosts(page, size, ctx)
	if err != nil {
		return err
	}

	categories, err := h.categoryService.GetAll(ctx)
	if err != nil {
		return err
	}

	user, loggedIn := ctx.Value(middleware.AuthUserKey).(m.AuthUser)

	data := m.ForumPageData{
		IsLoggedIn: loggedIn,
		Posts:      posts,
		Categories: categories,
		Pagination: helper.NewPaginationData("/forum", page, size, hasNext),
	}

	if loggedIn {
		data.Username = user.Username
	}

	return h.template.ExecuteTemplate(w, "index.html", data)
}

func (h *PostHandler) GetPost(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()

	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id <= 0 {
		return m.ErrBadRequest
	}

	post, err := h.service.GetPostByID(id, ctx)
	if err != nil {
		return err
	}

	comments, err := h.commentService.GetCommentsByPostID(id, ctx)
	if err != nil {
		return err
	}

	user, loggedIn := ctx.Value(middleware.AuthUserKey).(m.AuthUser)

	data := m.PostPageData{
		IsLoggedIn: loggedIn,
		Post:       post,
		Comments:   comments,
	}

	if loggedIn {
		data.Username = user.Username
	}

	return h.template.ExecuteTemplate(w, "post.html", data)
}

func (h *PostHandler) CreateComment(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()

	postID, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || postID <= 0 {
		return m.ErrBadRequest
	}

	user, ok := ctx.Value(middleware.AuthUserKey).(m.AuthUser)
	if !ok {
		return m.ErrUnauthorized
	}

	_, err = h.commentService.CreateComment(user.ID, postID, r.FormValue("content"), ctx)
	if err != nil {
		return err
	}

	http.Redirect(w, r, "/posts/"+strconv.Itoa(postID), http.StatusSeeOther)
	return nil
}
