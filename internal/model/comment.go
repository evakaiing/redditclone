package model

import "time"

type CommentVote struct {
	UserID    string `json:"userId" gorm:"primaryKey"`
	CommentID string `json:"commentId" gorm:"primaryKey"`
	Value     int    `json:"value"`
}

type Comment struct {
	ID        string    `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	Body      string    `json:"body" gorm:"type:text;not null"`
	CreatedAt time.Time `json:"created" gorm:"column:created_at;type:timestamp with time zone"`

	PostID   string  `json:"postId" gorm:"type:uuid;not null"`
	AuthorID string  `json:"-" gorm:"type:uuid;not null"`
	ParentID *string `json:"parentId,omitempty" gorm:"type:uuid"`

	Author *User `json:"author" gorm:"foreignKey:AuthorID"`

	Score int `json:"score" gorm:"default:0"`
}
