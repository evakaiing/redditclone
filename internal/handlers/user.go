package handlers

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	"redditclone/internal/dto"
	"redditclone/internal/model"
	"redditclone/internal/repository"
)

type UserHandler struct {
	UserRepo    repository.UserRepository
	SessionRepo repository.SessionRepository
}

func NewUserHandler(userRepo repository.UserRepository, sessionRepo repository.SessionRepository) *UserHandler {
	return &UserHandler{UserRepo: userRepo, SessionRepo: sessionRepo}
}

func (h *UserHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req dto.AuthRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		ErrorResponse(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if len(req.Password) < 8 {
		ErrorResponse(w, http.StatusBadRequest, "password too short")
		return
	}
	if req.Username == "" {
		ErrorResponse(w, http.StatusBadRequest, "username required")
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		ErrorResponse(w, http.StatusInternalServerError, "internal error")
		return
	}

	user := &model.User{
		Username:     req.Username,
		PasswordHash: string(hash),
		Role:         model.RoleUser,
	}

	if err := h.UserRepo.Create(r.Context(), user); err != nil {
		if errors.Is(err, model.ErrAlreadyExists) {
			ErrorResponse(w, http.StatusConflict, "username already taken")
			return
		}
		ErrorResponse(w, http.StatusInternalServerError, "internal error")
		return
	}

	access, err := generateAccessToken(user)
	if err != nil {
		ErrorResponse(w, http.StatusInternalServerError, "failed to generate token")
		return
	}

	refresh, err := generateRefreshToken()
	if err != nil {
		ErrorResponse(w, http.StatusInternalServerError, "failed to generate refresh token")
		return
	}

	s := &model.Session{
		UserID:    user.ID,
		Token:     refresh,
		ExpiresAt: time.Now().Add(30 * 24 * time.Hour),
	}
	if err := h.SessionRepo.Create(r.Context(), s); err != nil {
		ErrorResponse(w, http.StatusInternalServerError, "failed to create session")
		return
	}

	JSONResponse(w, http.StatusCreated, dto.AuthResponse{
		Token: access,
	})

}

func (h *UserHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req dto.AuthRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		ErrorResponse(w, http.StatusBadRequest, "invalid request")
		return
	}

	user, err := h.UserRepo.GetByUsername(r.Context(), req.Username)
	if err != nil {
		ErrorResponse(w, http.StatusUnauthorized, "invalid credentials")
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		ErrorResponse(w, http.StatusUnauthorized, "invalid credentials")
		return
	}

	access, err := generateAccessToken(user)
	if err != nil {
		ErrorResponse(w, http.StatusInternalServerError, "token error")
		return
	}

	refresh, err := generateRefreshToken()
	if err != nil {
		ErrorResponse(w, http.StatusInternalServerError, "refresh token error")
		return
	}

	s := &model.Session{
		UserID:    user.ID,
		Token:     refresh,
		ExpiresAt: time.Now().Add(30 * 24 * time.Hour),
	}
	if err := h.SessionRepo.Create(r.Context(), s); err != nil {
		ErrorResponse(w, http.StatusInternalServerError, "failed to create session")
		return
	}

	JSONResponse(w, http.StatusCreated, dto.AuthResponse{
		Token: access,
	})

}


func (h *UserHandler) Refresh(w http.ResponseWriter, r *http.Request) {
	var req struct {
		RefreshToken string `json:"refreshToken"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.RefreshToken == "" {
		ErrorResponse(w, http.StatusBadRequest, "refreshToken required")
		return
	}

	s, err := h.SessionRepo.GetByToken(r.Context(), req.RefreshToken)
	if err != nil {
		ErrorResponse(w, http.StatusUnauthorized, "invalid refresh token")
		return
	}
	if time.Now().After(s.ExpiresAt) {
		ErrorResponse(w, http.StatusUnauthorized, "refresh token expired")
		return
	}

	user, err := h.UserRepo.GetByID(r.Context(), s.UserID)
	if err != nil {
		ErrorResponse(w, http.StatusUnauthorized, "invalid refresh token")
		return
	}

	access, err := generateAccessToken(user)
	if err != nil {
		ErrorResponse(w, http.StatusInternalServerError, "token error")
		return
	}

	JSONResponse(w, http.StatusCreated, dto.AuthResponse{
		Token: access,
	})

}

func mustGetJWTSecret() []byte {
	sec := os.Getenv("JWT_SECRET")
	if sec == "" {
		panic("JWT_SECRET is not set")
	}
	return []byte(sec)
}

func generateAccessToken(user *model.User) (string, error) {
	claims := jwt.MapClaims{
		"user": map[string]string{
			"id":       user.ID,
			"username": user.Username,
			"role":     string(user.Role),
		},
		"exp": time.Now().Add(24 * time.Hour).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(mustGetJWTSecret())
}

func generateRefreshToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}
