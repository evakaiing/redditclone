package dto

type CreateCommentRequest struct {
	Comment  string  `json:"comment"`
	ParentID *string `json:"parentId,omitempty"`
}
