package middleware

import (
	"fmt"
	"strings"

	"github.com/go-playground/validator/v10"
)

func TranslateValidationError(err error) string {
	if validationErrs, ok := err.(validator.ValidationErrors); ok {
		for _, e := range validationErrs {
			field := e.Field()
			tag := e.Tag()

			switch tag {
			case "required":
				return fmt.Sprintf("Trường '%s' là bắt buộc", field)
			case "uuid":
				return fmt.Sprintf("Trường '%s' phải là UUID hợp lệ", field)
			case "email":
				return fmt.Sprintf("Trường '%s' phải là email hợp lệ", field)
			case "min":
				return fmt.Sprintf("Trường '%s' phải có ít nhất %s ký tự", field, e.Param())
			case "max":
				return fmt.Sprintf("Trường '%s' không được vượt quá %s ký tự", field, e.Param())
			}
		}
	}

	if strings.Contains(err.Error(), "EOF") {
		return "Body request không được để trống"
	}

	return "Dữ liệu không hợp lệ"
}
