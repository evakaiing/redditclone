package middleware

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"

	"github.com/golang-jwt/jwt/v5"
	"redditclone/internal/repository"
)

type contextKey string

const userContextKey = contextKey("user")

type UserData struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	Role     string `json:"role"`
}

func mustGetJWTSecret() []byte {
	s := strings.TrimSpace(os.Getenv("JWT_SECRET"))
	if s == "" {
		panic("JWT_SECRET is not set")
	}
	return []byte(s)
}

var jwtSecret = mustGetJWTSecret()

func jsonError(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"message": msg})
}

func Auth(userRepo repository.UserRepository) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if !strings.HasPrefix(authHeader, "Bearer ") {
				jsonError(w, http.StatusUnauthorized, "missing token")
				return
			}

			tokenString := strings.TrimPrefix(authHeader, "Bearer ")
			tokenString = strings.TrimSpace(tokenString)
			if tokenString == "" {
				jsonError(w, http.StatusUnauthorized, "missing token")
				return
			}

			token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
				if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
					return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
				}
				return jwtSecret, nil
			})
			if err != nil || !token.Valid {
				jsonError(w, http.StatusUnauthorized, "invalid token")
				return
			}

			claims, ok := token.Claims.(jwt.MapClaims)
			if !ok {
				jsonError(w, http.StatusUnauthorized, "invalid token claims")
				return
			}

			userMap, ok := claims["user"].(map[string]interface{})
			if !ok {
				jsonError(w, http.StatusUnauthorized, "invalid user data in token")
				return
			}

			id, okID := userMap["id"].(string)
			username, okUsername := userMap["username"].(string)
			role, okRole := userMap["role"].(string)
			if !okID || !okUsername || !okRole || id == "" || username == "" || role == "" {
				jsonError(w, http.StatusUnauthorized, "invalid user data in token")
				return
			}

			// пользователь существует в БД
			if _, err := userRepo.GetByID(r.Context(), id); err != nil {
				jsonError(w, http.StatusUnauthorized, "user not found")
				return
			}

			ctx := context.WithValue(r.Context(), userContextKey, UserData{
				ID:       id,
				Username: username,
				Role:     role,
			})
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func RequireRole(role string) func(http.Handler) http.Handler {
	return RequireAnyRole(role)
}

func RequireAnyRole(roles ...string) func(http.Handler) http.Handler {
	roleSet := make(map[string]struct{}, len(roles))
	for _, r := range roles {
		roleSet[r] = struct{}{}
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			user, ok := GetUser(r.Context())
			if !ok {
				jsonError(w, http.StatusUnauthorized, "unauthorized")
				return
			}

			if _, allowed := roleSet[user.Role]; !allowed {
				jsonError(w, http.StatusForbidden, "forbidden")
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

func GetUser(ctx context.Context) (UserData, bool) {
	user, ok := ctx.Value(userContextKey).(UserData)
	return user, ok
}
