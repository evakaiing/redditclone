package handlers

import (
	"encoding/json"
	"net/http"

	"errors"
	"redditclone/internal/dto"
	"redditclone/internal/middleware"
	"redditclone/internal/model"
	"redditclone/internal/repository"
	"strconv"
)

type AdminHandler struct {
	PostRepo  repository.PostRepository
	AdminRepo repository.AdminRepository
	UserRepo  repository.UserRepository
}

func NewAdminHandler(postRepo repository.PostRepository, admRepo repository.AdminRepository, userRepo repository.UserRepository) *AdminHandler {
	return &AdminHandler{PostRepo: postRepo, AdminRepo: admRepo, UserRepo: userRepo}
}

func (h *AdminHandler) BatchImport(w http.ResponseWriter, r *http.Request) {
	u, ok := middleware.GetUser(r.Context())
	if !ok {
		ErrorResponse(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	if u.Role != "admin" {
		ErrorResponse(w, http.StatusForbidden, "forbidden")
		return
	}

	var req dto.BatchImportRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || len(req.Posts) == 0 {
		ErrorResponse(w, http.StatusBadRequest, "invalid input")
		return
	}

	res, err := h.AdminRepo.ProcessBatchImport(r.Context(), u.ID, req.Posts)
	if err != nil {
		ErrorResponse(w, http.StatusInternalServerError, "batch import failed: "+err.Error())
		return
	}

	JSONResponse(w, http.StatusCreated, res)
}

func (h *AdminHandler) GetUserActivity(w http.ResponseWriter, r *http.Request) {
	res, err := h.AdminRepo.GetUserActivityStats(r.Context())
	if err != nil {
		ErrorResponse(w, http.StatusInternalServerError, "internal error")
		return
	}
	JSONResponse(w, http.StatusOK, res)
}

func (h *AdminHandler) GetPostAnalytics(w http.ResponseWriter, r *http.Request) {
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

	res, err := h.AdminRepo.GetPostAnalytics(r.Context(), limit, offset)
	if err != nil {
		ErrorResponse(w, http.StatusInternalServerError, "internal error")
		return
	}

	if res == nil {
		res = []model.PostAnalyticsView{}
	}

	JSONResponse(w, http.StatusOK, res)
}

func (h *AdminHandler) GetUserStatsFunction(w http.ResponseWriter, r *http.Request) {
	username := r.URL.Query().Get("username")
	if username == "" {
		ErrorResponse(w, http.StatusBadRequest, "missing username")
		return
	}

	user, err := h.UserRepo.GetByUsername(r.Context(), username)
	if err != nil {
		if errors.Is(err, model.ErrNotFound) {
			ErrorResponse(w, http.StatusNotFound, "user not found")
			return
		}
		ErrorResponse(w, http.StatusInternalServerError, "internal error")
		return
	}

	res, err := h.AdminRepo.GetUserPostsStats(r.Context(), user.Username)
	if err != nil {
		ErrorResponse(w, http.StatusInternalServerError, "internal error")
		return
	}

	if res == nil {
		res = []model.UserStatsResult{}
	}

	JSONResponse(w, http.StatusOK, res)
}
