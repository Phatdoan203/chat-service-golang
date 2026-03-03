package service

import (
	"test-service/internal/dto/request"
	"test-service/internal/models"
	"test-service/internal/repository"

	"github.com/google/uuid"
)

type ConversationService interface {
	CreateNewConversation(req *request.CreateConvRequest) (*models.Conversation, error)
}

type conversationService struct {
	conversationRepo repository.ConversationRepository
}

func NewConversationService(repo repository.ConversationRepository) ConversationService {
	return &conversationService{
		conversationRepo: repo,
	}
}

func (s *conversationService) CreateNewConversation(req *request.CreateConvRequest) (*models.Conversation, error) {
	parsedSessionID, err := uuid.Parse(req.SessionID)
	if err != nil {
		return nil, err
	}

	title := req.Title
	if title == "" {
		title = "New Chat Session"
	}

	newConv := &models.Conversation{
		ID:        uuid.New(),
		SessionID: parsedSessionID,
		Title:     title,
		Status:    "ACTIVE",
	}

	if err := s.conversationRepo.CreateConversation(newConv); err != nil {
		return nil, err
	}

	return newConv, nil
}
