package handlers

import (
	"encoding/json"
	"errors"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"net/http"
	"redditclone/internal/dto"
	"redditclone/internal/middleware"
	"redditclone/internal/model"
	"redditclone/internal/repository"
	"strconv"
	"strings"
)

func parsePagination(r *http.Request) (int, int) {
	limit := 20
	offset := 0
	if l := r.URL.Query().Get("limit"); l != "" {
		if val, err := strconv.Atoi(l); err == nil && val > 0 {
			limit = val
		}
	}
	if o := r.URL.Query().Get("offset"); o != "" {
		if val, err := strconv.Atoi(o); err == nil && val >= 0 {
			offset = val
		}
	}
	return limit, offset
}

type PostHandler struct {
	PostRepo repository.PostRepository
}

func NewPostHandler(repo repository.PostRepository) *PostHandler {
	return &PostHandler{PostRepo: repo}
}

func (h *PostHandler) List(w http.ResponseWriter, r *http.Request) {
	limit := 20
	offset := 0

	if l := r.URL.Query().Get("limit"); l != "" {
		if val, err := strconv.Atoi(l); err == nil {
			limit = val
		}
	}
	if o := r.URL.Query().Get("offset"); o != "" {
		if val, err := strconv.Atoi(o); err == nil {
			offset = val
		}
	}

	posts, err := h.PostRepo.GetAll(r.Context(), limit, offset)
	if err != nil {
		ErrorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}

	JSONResponse(w, http.StatusOK, posts)
}


func (h *PostHandler) GetByCategory(w http.ResponseWriter, r *http.Request) {
	categoryName := chi.URLParam(r, "category_name")
	if categoryName == "" {
		ErrorResponse(w, http.StatusBadRequest, "category_name required")
		return
	}

	limit, offset := parsePagination(r)

	posts, err := h.PostRepo.GetByCategory(r.Context(), categoryName, limit, offset)
	if err != nil {
		ErrorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}

	if posts == nil {
		posts = []*model.Post{}
	}

	JSONResponse(w, http.StatusOK, posts)
}

func (h *PostHandler) GetByAuthor(w http.ResponseWriter, r *http.Request) {
	username := chi.URLParam(r, "username")

	limit, offset := parsePagination(r)

	posts, err := h.PostRepo.GetByAuthor(r.Context(), username, limit, offset)
	if err != nil {
		ErrorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}

	if posts == nil {
		posts = []*model.Post{}
	}

	JSONResponse(w, http.StatusOK, posts)
}

func (h *PostHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	postID := chi.URLParam(r, "post_id")

	if _, err := uuid.Parse(postID); err != nil {
		ErrorResponse(w, http.StatusBadRequest, "invalid post_id format")
		return
	}

	post, err := h.PostRepo.GetByID(r.Context(), postID)
	if err != nil {
		ErrorResponse(w, http.StatusNotFound, "post not found")
		return
	}

	resp := dto.PostResponse{
		ID:               post.ID,
		Title:            post.Title,
		Type:             post.Type,
		URL:              post.URL,
		Text:             post.Text,
		Views:            post.Views,
		Category:         post.Category,
		Author:           post.Author,
		Votes:            post.Votes,
		Comments:         post.Comments,
		Created:          post.CreatedAt,
		UpvotePercentage: post.UpvotePercentage,
		Score:            post.Score,
		CommentsCount:    post.CommentsCount,
	}

	JSONResponse(w, http.StatusOK, resp)
}

func (h *PostHandler) Add(w http.ResponseWriter, r *http.Request) {
	var req dto.CreatePostRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		ErrorResponse(w, http.StatusBadRequest, "bad request")
		return
	}

	switch req.Type {
	case string(model.PostTypeText), string(model.PostTypeLink):
		// ok
	default:
		ErrorResponse(w, http.StatusBadRequest, "invalid post type")
		return
	}

	user, ok := middleware.GetUser(r.Context())
	if !ok {
		ErrorResponse(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	post := &model.Post{
		Title:    req.Title,
		Type:     model.PostType(req.Type),
		AuthorID: user.ID,
		Text:     req.Text,
		URL:      req.URL,
	}

	if err := h.PostRepo.Create(r.Context(), post, req.Category); err != nil {
		ErrorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}

	if post.Author == nil {
		post.Author = &model.User{
			ID:       user.ID,
			Username: user.Username,
			Role:     "user",
		}
	}

	if post.Category == nil {
		post.Category = &model.Category{
			ID:   post.CategoryID, 
			Name: req.Category,
		}
	}

	if req.Type == string(model.PostTypeText) && strings.TrimSpace(req.Text) == "" {
		ErrorResponse(w, http.StatusBadRequest, "text is required for text posts")
		return
	}
	if req.Type == string(model.PostTypeLink) && strings.TrimSpace(req.URL) == "" {
		ErrorResponse(w, http.StatusBadRequest, "url is required for link posts")
		return
	}

	if post.Votes == nil {
		post.Votes = []model.PostVote{}
	}
	if post.Comments == nil {
		post.Comments = []model.Comment{}
	}

	resp := dto.PostResponse{
		ID:               post.ID,
		Title:            post.Title,
		Type:             post.Type,
		URL:              post.URL,
		Text:             post.Text,
		Views:            post.Views,
		Category:         post.Category,
		Author:           post.Author,
		Votes:            post.Votes,
		Comments:         post.Comments,
		Created:          post.CreatedAt,
		UpvotePercentage: post.UpvotePercentage,
		Score:            post.Score,
		CommentsCount:    post.CommentsCount,
	}

	JSONResponse(w, http.StatusCreated, resp)
}

func (h *PostHandler) Vote(w http.ResponseWriter, r *http.Request, value int) {
	if value != -1 && value != 0 && value != 1 {
		ErrorResponse(w, http.StatusBadRequest, "invalid vote value")
		return
	}

	postID := chi.URLParam(r, "post_id")
	user, ok := middleware.GetUser(r.Context())
	if !ok {
		ErrorResponse(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var post *model.Post
	var err error

	if value == 0 {
		post, err = h.PostRepo.Unvote(r.Context(), postID, user.ID)
	} else {
		post, err = h.PostRepo.Vote(r.Context(), postID, user.ID, value)
	}

	if err != nil {
		if errors.Is(err, model.ErrNotFound) {
			ErrorResponse(w, http.StatusNotFound, "post not found")
			return
		}
		ErrorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}

	JSONResponse(w, http.StatusOK, post)
}

func (h *PostHandler) Upvote(w http.ResponseWriter, r *http.Request) {
	h.Vote(w, r, 1)
}

func (h *PostHandler) Downvote(w http.ResponseWriter, r *http.Request) {
	h.Vote(w, r, -1)
}

func (h *PostHandler) Unvote(w http.ResponseWriter, r *http.Request) {
	h.Vote(w, r, 0)
}

func (h *PostHandler) Delete(w http.ResponseWriter, r *http.Request) {
	postID := chi.URLParam(r, "post_id")
	user, ok := middleware.GetUser(r.Context())
	if !ok {
		ErrorResponse(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	post, err := h.PostRepo.GetByID(r.Context(), postID)
	if err != nil {
		if errors.Is(err, model.ErrNotFound) {
			ErrorResponse(w, http.StatusNotFound, "post not found")
			return
		}
		ErrorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}

	isOwner := post.AuthorID == user.ID
	isPrivileged := user.Role == string(model.RoleAdmin) || user.Role == string(model.RoleModerator)

	if !isOwner && !isPrivileged {
		ErrorResponse(w, http.StatusForbidden, "forbidden")
		return
	}

	if err := h.PostRepo.Delete(r.Context(), postID); err != nil {
		ErrorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}

	JSONResponse(w, http.StatusOK, map[string]string{"message": "success"})
}

func (h *PostHandler) Update(w http.ResponseWriter, r *http.Request) {
	u, ok := middleware.GetUser(r.Context())
	if !ok {
		ErrorResponse(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	postID := chi.URLParam(r, "post_id")
	if postID == "" {
		ErrorResponse(w, http.StatusBadRequest, "bad request")
		return
	}

	post, err := h.PostRepo.GetByID(r.Context(), postID)
	if err != nil {
		if errors.Is(err, model.ErrNotFound) {
			ErrorResponse(w, http.StatusNotFound, "post not found")
			return
		}
		ErrorResponse(w, http.StatusInternalServerError, "internal error")
		return
	}

	if u.Role != "admin" && u.Role != "moderator" && post.AuthorID != u.ID {
		ErrorResponse(w, http.StatusForbidden, "forbidden")
		return
	}

	var req dto.UpdatePostRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		ErrorResponse(w, http.StatusBadRequest, "bad request")
		return
	}

	if req.Type != nil && *req.Type != "text" && *req.Type != "link" {
		ErrorResponse(w, http.StatusBadRequest, "invalid post type")
		return
	}

	updated, err := h.PostRepo.Update(r.Context(), postID, req)
	if err != nil {
		if errors.Is(err, model.ErrNotFound) {
			ErrorResponse(w, http.StatusNotFound, "post not found")
			return
		}
		ErrorResponse(w, http.StatusInternalServerError, "internal error")
		return
	}

	JSONResponse(w, http.StatusOK, updated)
}
