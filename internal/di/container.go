package di

import (
	"context"
	"test-service/config"
	"test-service/internal/handlers"
	"test-service/internal/repository"
	"test-service/internal/service"

	"github.com/gin-gonic/gin"
	"go.uber.org/fx"
	"gorm.io/gorm"
)

func ProvideDB() *gorm.DB {
	return config.DB
}

func ProvideRouter(lc fx.Lifecycle) *gin.Engine {
	router := gin.Default()

	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			go router.Run()
			return nil
		},
	})

	return router
}

func RegisterRoutes(router *gin.Engine, convHandler *handlers.ConversationHandler) {
	api := router.Group("/api/v1")
	{
		conversations := api.Group("/conversations")
		{
			conversations.POST("", convHandler.CreateConversation)
		}
	}
}

var Module = fx.Options(
	fx.Provide(
		ProvideDB,
		ProvideRouter,
		repository.NewConversationRepository,
		service.NewConversationService,
		handlers.NewConversationHandler,
	),
	fx.Invoke(RegisterRoutes),
)
