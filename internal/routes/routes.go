package routes

import (
	"test-service/internal/handlers"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(router *gin.Engine, convHandler *handlers.ConversationHandler) {
	api := router.Group("/api/v1")
	{
		conversations := api.Group("/conversations")
		{
			conversations.POST("", convHandler.CreateConversation)
		}
	}
}
