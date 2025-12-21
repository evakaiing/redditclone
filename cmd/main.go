package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"

	"redditclone/internal/database"
	"redditclone/internal/handlers"
	customMiddleware "redditclone/internal/middleware"

	"redditclone/internal/repository/admin"
	"redditclone/internal/repository/comment"
	"redditclone/internal/repository/post"
	"redditclone/internal/repository/session"
	"redditclone/internal/repository/user"
)

func main() {
	db, err := database.NewPostgresDB()
	if err != nil {
		log.Fatalf("Failed to connect to DB: %v", err)
	}

	userRepo := user.NewRepository(db)
	sessionRepo := session.NewRepository(db)
	postRepo := post.NewRepository(db)
	commentRepo := comment.NewRepository(db)
	adminRepo := admin.NewRepository(db)

	userHandler := handlers.NewUserHandler(userRepo, sessionRepo)
	postHandler := handlers.NewPostHandler(postRepo)
	commentHandler := handlers.NewCommentHandler(commentRepo, postRepo)
	adminHandler := handlers.NewAdminHandler(postRepo, adminRepo, userRepo)

	r := chi.NewRouter()

	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"https://editor.swagger.io", "http://localhost:3000"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(60 * time.Second))

	r.Route("/api/admin", func(r chi.Router) {
		r.Use(customMiddleware.Auth(userRepo))
		r.Use(customMiddleware.RequireRole("admin"))

		r.Post("/import", adminHandler.BatchImport)
		r.Get("/analytics/users", adminHandler.GetUserActivity)
		r.Get("/analytics/posts", adminHandler.GetPostAnalytics)
		r.Get("/stats/user", adminHandler.GetUserStatsFunction)
	})

	r.Route("/api", func(r chi.Router) {
		r.Post("/register", userHandler.Register)
		r.Post("/login", userHandler.Login)

		r.Get("/posts", postHandler.List)
		r.Get("/posts/{category_name}", postHandler.GetByCategory)
		r.Get("/post/{post_id}", postHandler.GetByID)
		r.Get("/user/{username}", postHandler.GetByAuthor)
		r.Put("/post/{post_id}", postHandler.Update)

		r.Group(func(r chi.Router) {
			r.Use(customMiddleware.Auth(userRepo))

			r.Post("/posts", postHandler.Add)
			r.Delete("/post/{post_id}", postHandler.Delete)

			r.Post("/post/{post_id}", commentHandler.Add)
			r.Delete("/post/{post_id}/{comment_id}", commentHandler.Delete)

			r.Get("/post/{post_id}/upvote", postHandler.Upvote)
			r.Get("/post/{post_id}/downvote", postHandler.Downvote)
			r.Get("/post/{post_id}/unvote", postHandler.Unvote)
		})
	})

	rootHandler := func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Reddit Clone is running"))
	}

	r.Get("/", rootHandler)
	r.Head("/", rootHandler)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	server := &http.Server{
		Addr:         ":" + port,
		Handler:      r,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	go func() {
		log.Printf("Server starting on port %s...", port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited properly")
}
