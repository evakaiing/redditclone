package comment

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"github.com/google/uuid"
	"redditclone/internal/model"
	"redditclone/internal/repository"
)

var _ repository.CommentRepository = (*Repository)(nil)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(ctx context.Context, comment *model.Comment) (*model.Comment, error) {
	db := r.db.WithContext(ctx)

	if comment.ParentID == nil || *comment.ParentID == "" {
		if err := db.Omit("ParentID").Create(comment).Error; err != nil {
			return nil, err
		}
	} else {
		if _, err := uuid.Parse(*comment.ParentID); err != nil {
			return nil, model.ErrNotFound
		}
		if err := db.Create(comment).Error; err != nil {
			return nil, err
		}
	}

	return comment, nil
}

func (r *Repository) GetByID(ctx context.Context, id string) (*model.Comment, error) {
	var c model.Comment
	if err := r.db.WithContext(ctx).Preload("Author").First(&c, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, model.ErrNotFound
		}
		return nil, err
	}
	return &c, nil
}

func (r *Repository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&model.Comment{}, "id = ?", id).Error
}

func (r *Repository) GetByPostID(ctx context.Context, postID string) ([]*model.Comment, error) {
	var comments []*model.Comment
	if err := r.db.WithContext(ctx).
		Preload("Author").
		Where("post_id = ?", postID).
		Order("created_at DESC").
		Find(&comments).Error; err != nil {
		return nil, err
	}
	return comments, nil
}

func (r *Repository) Vote(ctx context.Context, commentID, userID string, voteValue int) (*model.Comment, error) {
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var vote model.CommentVote

		err := tx.Where("comment_id = ? AND user_id = ?", commentID, userID).First(&vote).Error

		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}

		if errors.Is(err, gorm.ErrRecordNotFound) {
			newVote := model.CommentVote{CommentID: commentID, UserID: userID, Value: voteValue}
			if err := tx.Create(&newVote).Error; err != nil {
				return err
			}
			if err := tx.Model(&model.Comment{ID: commentID}).UpdateColumn("score", gorm.Expr("score + ?", voteValue)).Error; err != nil {
				return err
			}
		} else {
			if vote.Value != voteValue {
				diff := voteValue - vote.Value
				vote.Value = voteValue
				if err := tx.Save(&vote).Error; err != nil {
					return err
				}
				if err := tx.Model(&model.Comment{ID: commentID}).UpdateColumn("score", gorm.Expr("score + ?", diff)).Error; err != nil {
					return err
				}
			}
		}
		return nil
	})

	if err != nil {
		return nil, err
	}

	var c model.Comment
	err = r.db.WithContext(ctx).Preload("Author").First(&c, "id = ?", commentID).Error
	return &c, err
}
