package session

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"redditclone/internal/model"
	"redditclone/internal/repository"
)

var _ repository.SessionRepository = (*Repository)(nil)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(ctx context.Context, session *model.Session) error {
	if session.ID == "" {
		return r.db.WithContext(ctx).Omit("ID").Create(session).Error
	}
	return r.db.WithContext(ctx).Create(session).Error
}

func (r *Repository) GetByToken(ctx context.Context, token string) (*model.Session, error) {
	var session model.Session
	err := r.db.WithContext(ctx).
		Where("refresh_token = ?", token).
		First(&session).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, model.ErrNotFound
		}
		return nil, err
	}

	return &session, nil
}
