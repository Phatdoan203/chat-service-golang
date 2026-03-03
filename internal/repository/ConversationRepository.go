package repository

import (
	"test-service/internal/models"

	"gorm.io/gorm"
)

type ConversationRepository interface {
	CreateConversation(conv *models.Conversation) error
}

type convRepo struct {
	db *gorm.DB
}

// Contructors
func NewConversationRepository(db *gorm.DB) ConversationRepository {
	return &convRepo{db: db}
}

func (r *convRepo) CreateConversation(conv *models.Conversation) error {
	return r.db.Create(conv).Error
}
