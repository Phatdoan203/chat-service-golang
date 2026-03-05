package request

type CreateConvRequest struct {
	SessionID string `json:"session_id" binding:"required,uuid"`
	Title     string `json:"title"`
}
