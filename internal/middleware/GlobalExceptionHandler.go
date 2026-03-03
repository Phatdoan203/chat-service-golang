package middleware

import (
	"net/http"
	errorhandlers "test-service/pkg/error-handlers"
	"test-service/pkg/log"
	"test-service/pkg/utils"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func ErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next() // Cho phép các handler chạy hết

		// Sau khi handler chạy xong, kiểm tra xem có lỗi trong c.Errors không
		if len(c.Errors) > 0 {
			err := c.Errors.Last().Err

			var res utils.Response
			var statusCode int

			// Kiểm tra xem lỗi có phải do mình chủ động ném ra (AppError) không
			if appErr, ok := err.(*errorhandlers.AppError); ok {
				statusCode = appErr.StatusCode
				res = utils.Response{
					Success: false,
					Message: appErr.Message,
					Code:    appErr.Code,
				}
			} else {
				// Lỗi hệ thống không xác định (SQL error, Panic, v.v.)
				statusCode = http.StatusInternalServerError
				res = utils.Response{
					Success: false,
					Message: "Internal Server Error",
					Code:    "SYSTEM_ERROR",
				}
				// Log lỗi chi tiết cho dev xem (có màu từ Zap)
				log.Log.Error("System Error", zap.Error(err))
			}

			c.JSON(statusCode, res)
			c.Abort() // Dừng xử lý
		}
	}
}
