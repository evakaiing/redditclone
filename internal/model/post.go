package model

import (
	"time"
)

type PostType string

const (
	PostTypeLink PostType = "link"
	PostTypeText PostType = "text"
)

type PostVote struct {
	UserID string `json:"userId" gorm:"primaryKey"`
	PostID string `json:"postId" gorm:"primaryKey"`
	Vote   int    `json:"value" gorm:"column:vote;not null"`
}

type Category struct {
	ID   string `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	Name string `json:"name" gorm:"unique;not null"`
}

type Post struct {
	ID        string    `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	Title     string    `json:"title" gorm:"not null"`
	Type      PostType  `json:"type" gorm:"not null"`
	URL       string    `json:"url,omitempty"`
	Text      string    `json:"text,omitempty"`
	Views     int       `json:"views" gorm:"default:0"`
	CreatedAt time.Time `json:"created"`

	AuthorID   string `json:"-" gorm:"type:uuid;not null"`
	CategoryID string `json:"-" gorm:"type:uuid;not null"`

	Author   *User     `json:"author" gorm:"foreignKey:AuthorID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
	Category *Category `json:"category" gorm:"foreignKey:CategoryID"`

	Comments []Comment  `json:"comments" gorm:"foreignKey:PostID;constraint:OnDelete:CASCADE;"`
	Votes    []PostVote `json:"votes" gorm:"foreignKey:PostID;constraint:OnDelete:CASCADE;"`

	CommentsCount int `gorm:"-" json:"commentsCount"`
	Score         int `json:"score" gorm:"default:0"`

	UpvotePercentage int  `json:"upvotePercentage" gorm:"-"`
	IsSaved          bool `json:"isSaved" gorm:"-"`
}

type SavedPost struct {
	UserID string    `json:"userId" gorm:"primaryKey"`
	PostID string    `json:"postId" gorm:"primaryKey"`
	Date   time.Time `json:"date" gorm:"autoCreateTime"`
}
