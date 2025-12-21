package handlers

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"redditclone/internal/dto"
	"redditclone/internal/middleware"
	"redditclone/internal/model"
	"redditclone/internal/repository"
)

type CommentHandler struct {
	CommentRepo repository.CommentRepository
	PostRepo    repository.PostRepository
}

func NewCommentHandler(commentRepo repository.CommentRepository, postRepo repository.PostRepository) *CommentHandler {
	return &CommentHandler{CommentRepo: commentRepo, PostRepo: postRepo}
}

func (h *CommentHandler) Add(w http.ResponseWriter, r *http.Request) {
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

	if len(postID) != 36 {
		ErrorResponse(w, http.StatusNotFound, "bad request")
		return
	}

	if _, err := uuid.Parse(postID); err != nil {
		ErrorResponse(w, http.StatusNotFound, "bad request")
		return
	}

	if _, err := h.PostRepo.GetByID(r.Context(), postID); err != nil {
		if errors.Is(err, model.ErrNotFound) {
			ErrorResponse(w, http.StatusNotFound, "post not found")
			return
		}
		ErrorResponse(w, http.StatusInternalServerError, "internal error")
		return
	}

	var req dto.CreateCommentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Comment == "" {
		ErrorResponse(w, http.StatusBadRequest, "bad request")
		return
	}

	c := &model.Comment{
		Body:     req.Comment,
		PostID:   postID,
		AuthorID: u.ID,
		ParentID: req.ParentID,
	}

	created, err := h.CommentRepo.Create(r.Context(), c)
	if err != nil {
		ErrorResponse(w, http.StatusInternalServerError, "internal error")
		return
	}

	JSONResponse(w, http.StatusCreated, created)
}

func (h *CommentHandler) Delete(w http.ResponseWriter, r *http.Request) {
	u, ok := middleware.GetUser(r.Context())
	if !ok {
		ErrorResponse(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	commentID := chi.URLParam(r, "comment_id")
	if commentID == "" {
		ErrorResponse(w, http.StatusBadRequest, "bad request")
		return
	}

	c, err := h.CommentRepo.GetByID(r.Context(), commentID)
	if err != nil {
		if errors.Is(err, model.ErrNotFound) {
			ErrorResponse(w, http.StatusNotFound, "comment not found")
			return
		}
		ErrorResponse(w, http.StatusInternalServerError, "internal error")
		return
	}

	if u.Role != "admin" && u.Role != "moderator" && c.AuthorID != u.ID {
		ErrorResponse(w, http.StatusForbidden, "forbidden")
		return
	}

	if err := h.CommentRepo.Delete(r.Context(), commentID); err != nil {
		if errors.Is(err, model.ErrNotFound) {
			ErrorResponse(w, http.StatusNotFound, "comment not found")
			return
		}
		ErrorResponse(w, http.StatusInternalServerError, "internal error")
		return
	}

	JSONResponse(w, http.StatusOK, map[string]string{"message": "success"})
}
