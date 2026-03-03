package utils

type Response struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
	Code    string      `json:"code,omitempty"`
}

// Hàm bổ trợ để trả về response nhanh
func NewResponse(success bool, msg string, data interface{}) Response {
	return Response{
		Success: success,
		Message: msg,
		Data:    data,
	}
}
