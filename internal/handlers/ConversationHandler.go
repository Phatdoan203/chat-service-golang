package handlers

import (
	"net/http"
	"test-service/internal/dto/request"
	"test-service/internal/middleware"
	"test-service/internal/service"
	"test-service/pkg/utils"

	"github.com/gin-gonic/gin"
)

type ConversationHandler struct {
	convService service.ConversationService
}

func NewConversationHandler(service service.ConversationService) *ConversationHandler {
	return &ConversationHandler{
		convService: service,
	}
}

func (h *ConversationHandler) CreateConversation(c *gin.Context) {
	var req request.CreateConvRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, utils.NewResponse(false, middleware.TranslateValidationError(err), nil))
		return
	}

	conv, err := h.convService.CreateNewConversation(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.NewResponse(false, err.Error(), nil))
		return
	}

	c.JSON(http.StatusCreated, utils.NewResponse(true, "Tạo conversation thành công", conv))
}
