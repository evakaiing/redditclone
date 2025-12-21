package dto

type AuthRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type AuthResponse struct {
	Token string `json:"token"`
}

type BatchImportPost struct {
	Title          string `json:"title"`
	Type           string `json:"type"`
	Category       string `json:"category"`
	Text           string `json:"text"`
	URL            string `json:"url"`
	AuthorUsername string `json:"author_username"`
}

type BatchImportRequest struct {
	Posts []BatchImportPost `json:"posts"`
}

type BatchImportResponse struct {
	Message      string `json:"message"`
	SuccessCount int    `json:"successCount"`
	FailedCount  int    `json:"failedCount"`
}
