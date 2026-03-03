package models

import (
	"time"

	"github.com/google/uuid"
)

type Message struct {
	ID             uuid.UUID `json:"id" gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	ConversationID uuid.UUID `json:"conversation_id" gorm:"type:uuid;not null"`
	Role           string    `json:"role" gorm:"type:varchar(20);not null;check:role IN ('user', 'assistant')"`
	Content        string    `json:"content" gorm:"type:text;not null"`
	ModelUsed      string    `json:"model_used" gorm:"size:100"`
	LatencyMs      int       `json:"latency_ms"`
	CreatedAt      time.Time `json:"created_at"`
}
