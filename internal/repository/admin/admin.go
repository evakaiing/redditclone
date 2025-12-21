package admin

import (
	"context"
	"encoding/json"
	"log"
	"strings"

	"redditclone/internal/dto"
	"redditclone/internal/model"
	"redditclone/internal/repository"

	"gorm.io/gorm"
)

var _ repository.AdminRepository = (*Repository)(nil)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) GetUserActivityStats(ctx context.Context) ([]model.UserActivityView, error) {
	var results []model.UserActivityView
	err := r.db.WithContext(ctx).Table("v_user_activity").Scan(&results).Error
	return results, err
}

func (r *Repository) GetPostAnalytics(ctx context.Context, limit, offset int) ([]model.PostAnalyticsView, error) {
	var results []model.PostAnalyticsView

	err := r.db.WithContext(ctx).
		Table("v_post_analytics").
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Scan(&results).Error

	return results, err
}

func (r *Repository) GetUserPostsStats(ctx context.Context, username string) ([]model.UserStatsResult, error) {
	var results []model.UserStatsResult
	query := "SELECT * FROM get_user_posts_stats(?)"
	err := r.db.WithContext(ctx).Raw(query, username).Scan(&results).Error
	return results, err
}

func (r *Repository) LogImportError(ctx context.Context, adminUserID string, payload any, errText string) error {
	b, err := json.Marshal(payload)
	if err != nil {
		log.Printf("[AdminRepo] Error marshaling payload for log: %v", err)
		return err
	}

	log.Printf("[BatchImport Error] AdminID=%s Error=%s Payload=%s", adminUserID, errText, string(b))

	rec := &model.ImportError{
		AdminUserID: adminUserID,
		PostPayload: b,
		ErrorText:   errText,
	}
	return r.db.WithContext(ctx).Create(rec).Error
}

func (r *Repository) ProcessBatchImport(ctx context.Context, adminUserID string, posts []dto.BatchImportPost) (dto.BatchImportResponse, error) {
	var successCount, failedCount int

	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {

		uniqueCatNames := make(map[string]struct{})
		for _, p := range posts {
			if name := strings.TrimSpace(p.Category); name != "" {
				uniqueCatNames[name] = struct{}{}
			}
		}

		catNameIDMap := make(map[string]string)
		for name := range uniqueCatNames {
			var cat model.Category
			if err := tx.Where(model.Category{Name: name}).FirstOrCreate(&cat).Error; err != nil {
				log.Printf("[BatchImport] Failed to resolve category '%s': %v", name, err)
				return err
			}
			catNameIDMap[name] = cat.ID
		}

		usernames := make([]string, 0)
		for _, p := range posts {
			if strings.TrimSpace(p.AuthorUsername) != "" {
				usernames = append(usernames, p.AuthorUsername)
			}
		}

		userMap := make(map[string]string)
		if len(usernames) > 0 {
			var users []model.User
			if err := tx.Where("username IN ?", usernames).Find(&users).Error; err != nil {
				log.Printf("[BatchImport] Failed to fetch users: %v", err)
				return err
			}
			for _, u := range users {
				userMap[u.Username] = u.ID
			}
		}

		var postsToInsert []*model.Post

		for _, p := range posts {
			errMsg := validatePost(p)
			if errMsg != "" {
				_ = logImportErrorTx(tx, adminUserID, p, "invalid input: "+errMsg)
				failedCount++
				continue
			}

			catName := strings.TrimSpace(p.Category)
			catID, ok := catNameIDMap[catName]
			if !ok {
				_ = logImportErrorTx(tx, adminUserID, p, "internal error: category not resolved")
				failedCount++
				continue
			}

			authorID := adminUserID
			if strings.TrimSpace(p.AuthorUsername) != "" {
				if id, found := userMap[p.AuthorUsername]; found {
					authorID = id
				} else {
					_ = logImportErrorTx(tx, adminUserID, p, "unknown author_username")
					failedCount++
					continue
				}
			}

			post := &model.Post{
				Title:      strings.TrimSpace(p.Title),
				Type:       model.PostType(p.Type),
				Text:       p.Text,
				URL:        p.URL,
				AuthorID:   authorID,
				CategoryID: catID,
			}

			postsToInsert = append(postsToInsert, post)
		}

		if len(postsToInsert) > 0 {
			if err := tx.CreateInBatches(postsToInsert, 100).Error; err != nil {
				log.Printf("[BatchImport] Bulk insert failed: %v", err)
				return err
			}
			successCount = len(postsToInsert)
		}

		return nil
	})

	if err != nil {
		return dto.BatchImportResponse{}, err
	}

	return dto.BatchImportResponse{
		Message:      "success",
		SuccessCount: successCount,
		FailedCount:  failedCount,
	}, nil
}

func validatePost(p dto.BatchImportPost) string {
	if strings.TrimSpace(p.Title) == "" || strings.TrimSpace(p.Type) == "" {
		return "title/type required"
	}
	if p.Type != "text" && p.Type != "link" {
		return "invalid type"
	}
	if strings.TrimSpace(p.Category) == "" {
		return "category required"
	}
	if p.Type == "text" && strings.TrimSpace(p.Text) == "" {
		return "text required for text post"
	}
	if p.Type == "link" && strings.TrimSpace(p.URL) == "" {
		return "url required for link post"
	}
	return ""
}

func logImportErrorTx(tx *gorm.DB, adminUserID string, payload any, errText string) error {
	b, _ := json.Marshal(payload)

	log.Printf("[BatchImport Error] AdminID=%s Error='%s' Payload=%s", adminUserID, errText, string(b))

	rec := &model.ImportError{
		AdminUserID: adminUserID,
		PostPayload: b,
		ErrorText:   errText,
	}
	return tx.Create(rec).Error
}
