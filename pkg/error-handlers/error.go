package errorhandlers

import "net/http"

type AppError struct {
	StatusCode int    `json:"-"`
	Message    string `json:"message"`
	Code       string `json:"code"`
}

func (e *AppError) Error() string {
	return e.Message
}

// Các hàm tạo lỗi nhanh (Helper)
func BadRequest(msg, code string) *AppError {
	return &AppError{StatusCode: http.StatusBadRequest, Message: msg, Code: code}
}

func Internal(msg string) *AppError {
	return &AppError{StatusCode: http.StatusInternalServerError, Message: msg, Code: "INTERNAL_ERROR"}
}
