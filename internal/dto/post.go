package dto

import (
	"redditclone/internal/model"
	"time"
)

type CreatePostRequest struct {
	Title    string `json:"title"`
	Type     string `json:"type"`
	Category string `json:"category"`
	Text     string `json:"text"`
	URL      string `json:"url"`
}

type PostResponse struct {
	ID               string           `json:"id"`
	Title            string           `json:"title"`
	Type             model.PostType   `json:"type"`
	URL              string           `json:"url,omitempty"`
	Text             string           `json:"text,omitempty"`
	Views            int              `json:"views"`
	Category         *model.Category  `json:"category"`
	Author           *model.User      `json:"author"`
	Votes            []model.PostVote `json:"votes"`
	Comments         []model.Comment  `json:"comments,omitempty"`
	CommentsCount    int              `gorm:"-" json:"commentsCount"`
	Created          time.Time        `json:"created"`
	UpvotePercentage int              `json:"upvotePercentage"`
	Score            int              `json:"score"`
}

type UpdatePostRequest struct {
	Title    *string `json:"title,omitempty"`
	Type     *string `json:"type,omitempty"`
	Category *string `json:"category,omitempty"`
	Text     *string `json:"text,omitempty"`
	URL      *string `json:"url,omitempty"`
}
