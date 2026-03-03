package request

type CreateConvRequest struct {
	// binding:"required,uuid" đảm bảo session_id không trống và đúng định dạng UUID
	SessionID string `json:"session_id" binding:"required,uuid"`
	Title     string `json:"title"`
}
