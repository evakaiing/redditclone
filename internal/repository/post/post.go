package post

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"redditclone/internal/dto"
	"redditclone/internal/model"
	"redditclone/internal/repository"
)

var _ repository.PostRepository = (*Repository)(nil)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

type postResult struct {
	ID              string
	Title           string
	Type            string
	Text            string
	URL             string
	Views           int
	CreatedAt       time.Time
	AuthorID        string
	AuthorName      string
	AuthorRole      string
	AuthorCreatedAt time.Time
	CategoryID      string
	CategoryName    string
	Score           int
	Upvotes         int
	Downvotes       int
	CommentCount    int
}

func mapResultsToPosts(results []postResult) []*model.Post {
	posts := make([]*model.Post, 0, len(results))
	for _, res := range results {
		upvotePercentage := 0
		totalVotes := res.Upvotes + res.Downvotes
		if totalVotes > 0 {
			upvotePercentage = int((float64(res.Upvotes) / float64(totalVotes)) * 100)
		}

		post := &model.Post{
			ID:               res.ID,
			Title:            res.Title,
			Type:             model.PostType(res.Type),
			Text:             res.Text,
			URL:              res.URL,
			Views:            res.Views,
			CreatedAt:        res.CreatedAt,
			Score:            res.Score,
			UpvotePercentage: upvotePercentage,
			Author: &model.User{
				ID:        res.AuthorID,
				Username:  res.AuthorName,
				Role:      model.UserRole(res.AuthorRole),
				CreatedAt: res.AuthorCreatedAt,
			},
			AuthorID:      res.AuthorID,
			CommentsCount: res.CommentCount,
			Comments:      nil,
			Votes:         []model.PostVote{},
		}

		if res.CategoryName != "" {
			post.Category = &model.Category{
				ID:   res.CategoryID,
				Name: res.CategoryName,
			}
		}

		if post.Votes == nil {
			post.Votes = []model.PostVote{}
		}
		if post.Comments == nil {
			post.Comments = []model.Comment{}
		}

		posts = append(posts, post)
	}
	return posts
}

func (r *Repository) GetAll(ctx context.Context, limit, offset int) ([]*model.Post, error) {
	var results []postResult

	query := `
        SELECT * FROM v_posts_feed 
        ORDER BY created_at DESC 
        LIMIT ? OFFSET ?`

	if err := r.db.WithContext(ctx).Raw(query, limit, offset).Scan(&results).Error; err != nil {
		return nil, err
	}

	return mapResultsToPosts(results), nil
}

func (r *Repository) GetByCategory(ctx context.Context, categoryName string, limit, offset int) ([]*model.Post, error) {
	var results []postResult

	query := `
        SELECT * FROM v_posts_feed
        WHERE category_id = (SELECT id FROM categories WHERE name = ? LIMIT 1)
        ORDER BY created_at DESC
        LIMIT ? OFFSET ?`

	if err := r.db.WithContext(ctx).Raw(query, categoryName, limit, offset).Scan(&results).Error; err != nil {
		return nil, err
	}
	return mapResultsToPosts(results), nil
}

func (r *Repository) GetByAuthor(ctx context.Context, username string, limit, offset int) ([]*model.Post, error) {
	var results []postResult

	query := `
        SELECT * FROM v_posts_feed 
        WHERE author_name = ? 
        ORDER BY created_at DESC
        LIMIT ? OFFSET ?`

	if err := r.db.WithContext(ctx).Raw(query, username, limit, offset).Scan(&results).Error; err != nil {
		return nil, err
	}

	return mapResultsToPosts(results), nil
}

func (r *Repository) GetByID(ctx context.Context, id string) (*model.Post, error) {
	var res postResult

	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&model.Post{}).Where("id = ?", id).UpdateColumn("views", gorm.Expr("views + 1")).Error; err != nil {
			return err
		}

		query := `
			SELECT
				p.id, p.title, p.type, p.text, p.url, p.views, p.created_at,
				u.id AS author_id, u.username AS author_name, u.role AS author_role, u.created_at AS author_created_at,
				
				COALESCE(CAST(c.id AS TEXT), '') AS category_id,
				COALESCE(c.name, '') AS category_name,

				COALESCE(SUM(CASE WHEN pv.vote = 1 THEN 1 ELSE 0 END), 0)  AS upvotes,
				COALESCE(SUM(CASE WHEN pv.vote = -1 THEN 1 ELSE 0 END), 0) AS downvotes,
				COALESCE(SUM(pv.vote), 0)                                  AS score,

				(SELECT COUNT(*) FROM comments cm WHERE cm.post_id = p.id) AS comment_count
			FROM posts p
			JOIN users u ON u.id = p.author_id
			LEFT JOIN categories c ON c.id = p.category_id
			LEFT JOIN post_votes pv ON pv.post_id = p.id
			WHERE p.id = ?
			GROUP BY p.id, u.id, c.id;
		`
		if err := tx.Raw(query, id).Scan(&res).Error; err != nil {
			return err
		}
		if res.ID == "" {
			return model.ErrNotFound
		}
		return nil
	})

	if err != nil {
		if errors.Is(err, model.ErrNotFound) {
			return nil, model.ErrNotFound
		}
		return nil, err
	}

	var comments []model.Comment
	if err := r.db.WithContext(ctx).Preload("Author").Where("post_id = ?", id).Order("created_at DESC").Find(&comments).Error; err != nil {
		return nil, err
	}

	var votes []model.PostVote
	if err := r.db.WithContext(ctx).Where("post_id = ?", id).Find(&votes).Error; err != nil {
		return nil, err
	}

	post := mapResultsToPosts([]postResult{res})[0]
	post.Comments = comments
	post.Votes = votes

	return post, nil
}

func (r *Repository) Create(ctx context.Context, post *model.Post, categoryName string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var cat model.Category
		if err := tx.Where(model.Category{Name: categoryName}).FirstOrCreate(&cat).Error; err != nil {
			return err
		}

		post.CategoryID = cat.ID
		if err := tx.Create(post).Error; err != nil {
			return err
		}

		post.Category = &cat
		return nil
	})
}

func (r *Repository) Update(ctx context.Context, postID string, req dto.UpdatePostRequest) (*model.Post, error) {
	var p model.Post
	if err := r.db.WithContext(ctx).First(&p, "id = ?", postID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, model.ErrNotFound
		}
		return nil, err
	}

	if req.Title != nil {
		p.Title = *req.Title
	}
	if req.Type != nil {
		p.Type = model.PostType(*req.Type)
	}
	if req.Text != nil {
		p.Text = *req.Text
	}
	if req.URL != nil {
		p.URL = *req.URL
	}

	if req.Category != nil {
		var cat model.Category
		err := r.db.WithContext(ctx).First(&cat, "name = ?", *req.Category).Error
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				cat = model.Category{Name: *req.Category}
				if err := r.db.WithContext(ctx).Create(&cat).Error; err != nil {
					return nil, err
				}
			} else {
				return nil, err
			}
		}
		p.CategoryID = cat.ID
	}

	if err := r.db.WithContext(ctx).Save(&p).Error; err != nil {
		return nil, err
	}

	full, err := r.GetByID(ctx, p.ID)
	if err != nil {
		return &p, nil
	}
	return full, nil
}

func (r *Repository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&model.Post{}, "id = ?", id).Error
}

func (r *Repository) Vote(ctx context.Context, postID, userID string, voteValue int) (*model.Post, error) {
	var exists int64
	if err := r.db.WithContext(ctx).Model(&model.Post{}).Where("id = ?", postID).Count(&exists).Error; err != nil {
		return nil, err
	}
	if exists == 0 {
		return nil, model.ErrNotFound
	}

	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var vote model.PostVote
		err := tx.Where("post_id = ? AND user_id = ?", postID, userID).First(&vote).Error

		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}

		if errors.Is(err, gorm.ErrRecordNotFound) {
			newVote := model.PostVote{PostID: postID, UserID: userID, Vote: voteValue}
			if err := tx.Create(&newVote).Error; err != nil {
				return err
			}
		} else {
			if vote.Vote != voteValue {
				vote.Vote = voteValue
				if err := tx.Save(&vote).Error; err != nil {
					return err
				}
			}
		}
		return nil
	})

	if err != nil {
		return nil, err
	}

	return r.GetByID(ctx, postID)
}

func (r *Repository) Unvote(ctx context.Context, postID, userID string) (*model.Post, error) {
	var exists int64
	if err := r.db.WithContext(ctx).Model(&model.Post{}).Where("id = ?", postID).Count(&exists).Error; err != nil {
		return nil, err
	}

	if exists == 0 {
		return nil, model.ErrNotFound
	}

	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var vote model.PostVote
		if err := tx.Where("post_id = ? AND user_id = ?", postID, userID).First(&vote).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil // голоса и так нет
			}
			return err
		}

		if err := tx.Delete(&vote).Error; err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return r.GetByID(ctx, postID)
}

func (r *Repository) Save(ctx context.Context, postID, userID string) error {
	saved := model.SavedPost{
		UserID: userID,
		PostID: postID,
	}
	err := r.db.WithContext(ctx).
		Clauses(clause.OnConflict{DoNothing: true}).
		Create(&saved).Error

	return err
}

func (r *Repository) Unsave(ctx context.Context, postID, userID string) error {
	err := r.db.WithContext(ctx).
		Where("post_id = ? AND user_id = ?", postID, userID).
		Delete(&model.SavedPost{}).Error

	return err
}

func (r *Repository) BatchCreate(ctx context.Context, posts []*model.Post) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		categoryMap := make(map[string]*model.Category)
		for _, post := range posts {
			if post.Category != nil && post.Category.Name != "" {
				if _, exists := categoryMap[post.Category.Name]; !exists {
					var cat model.Category
					if err := tx.Where(model.Category{Name: post.Category.Name}).FirstOrCreate(&cat).Error; err != nil {
						return err
					}
					categoryMap[post.Category.Name] = &cat
				}
			}
		}

		for _, post := range posts {
			if post.Category != nil {
				if cat, ok := categoryMap[post.Category.Name]; ok {
					post.CategoryID = cat.ID
					post.Category = nil
				}
			}
		}
		if err := tx.CreateInBatches(posts, 100).Error; err != nil {
			return err
		}

		return nil
	})
}
