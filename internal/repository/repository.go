package repository

import (
	"context"
	"redditclone/internal/dto"
	"redditclone/internal/model"
)

type UserRepository interface {
	Create(ctx context.Context, u *model.User) error
	GetByUsername(ctx context.Context, username string) (*model.User, error)
	GetByID(ctx context.Context, id string) (*model.User, error)
}

type PostRepository interface {
	GetAll(ctx context.Context, limit, offset int) ([]*model.Post, error)
	GetByCategory(ctx context.Context, categoryName string, limit, offset int) ([]*model.Post, error)
	GetByAuthor(ctx context.Context, username string, limit, offset int) ([]*model.Post, error)
	GetByID(ctx context.Context, id string) (*model.Post, error)
	Create(ctx context.Context, post *model.Post, categoryName string) error
	Delete(ctx context.Context, id string) error

	BatchCreate(ctx context.Context, posts []*model.Post) error

	Vote(ctx context.Context, postID, userID string, voteValue int) (*model.Post, error)
	Unvote(ctx context.Context, postID, userID string) (*model.Post, error)

	Save(ctx context.Context, postID, userID string) error
	Unsave(ctx context.Context, postID, userID string) error

	Update(ctx context.Context, postID string, req dto.UpdatePostRequest) (*model.Post, error)
}

type CommentRepository interface {
	Create(ctx context.Context, c *model.Comment) (*model.Comment, error)
	Delete(ctx context.Context, id string) error
	GetByPostID(ctx context.Context, postID string) ([]*model.Comment, error)
	GetByID(ctx context.Context, id string) (*model.Comment, error)
	Vote(ctx context.Context, commentID, userID string, voteValue int) (*model.Comment, error)
}

type SessionRepository interface {
	Create(ctx context.Context, s *model.Session) error
	GetByToken(ctx context.Context, token string) (*model.Session, error)
}

type AdminRepository interface {
	ProcessBatchImport(ctx context.Context, adminUserID string, posts []dto.BatchImportPost) (dto.BatchImportResponse, error)
	GetUserActivityStats(ctx context.Context) ([]model.UserActivityView, error)
	GetPostAnalytics(ctx context.Context, limit, offset int) ([]model.PostAnalyticsView, error)
	GetUserPostsStats(ctx context.Context, username string) ([]model.UserStatsResult, error)
}
