package model

import (
	"time"
)

type ImportError struct {
	ID          string    `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	CreatedAt   time.Time `gorm:"autoCreateTime"`
	AdminUserID string    `gorm:"type:uuid;not null"`
	PostPayload []byte    `gorm:"type:jsonb;not null"`
	ErrorText   string    `gorm:"type:text;not null"`
}

type UserActivityView struct {
	ID            string `json:"id"`
	Username      string `json:"username"`
	PostsCount    int    `json:"posts_count"`
	CommentsCount int    `json:"comments_count"`
	TotalRating   int    `json:"total_rating"`
}

type PostAnalyticsView struct {
	ID            string    `json:"id"`
	Title         string    `json:"title"`
	CreatedAt     time.Time `json:"created_at"`
	CategoryName  string    `json:"category_name"`
	AuthorName    string    `json:"author_name"`
	Views         int       `json:"views"`
	CommentsCount int       `json:"comments_count"`
	Upvotes       int       `json:"upvotes"`
	Downvotes     int       `json:"downvotes"`
}

type UserStatsResult struct {
	PostTitle string    `json:"post_title"`
	PostScore int       `json:"post_score"`
	CreatedAt time.Time `json:"created_at"`
}
