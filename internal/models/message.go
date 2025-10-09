package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type MessageRole string

const (
	RoleUser      MessageRole = "user"
	RoleAssistant MessageRole = "assistant"
)

type Message struct {
	ID             uuid.UUID   `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	ConversationID uuid.UUID   `gorm:"type:uuid;not null;index" json:"conversationId"`
	Role           MessageRole `gorm:"type:varchar(20);not null" json:"role"`
	Content        string      `gorm:"type:text;not null" json:"content"`
	ResponseTimeMs *int        `gorm:"type:integer" json:"responseTimeMs,omitempty"`
	CreatedAt      time.Time   `json:"createdAt"`

	// Relationships
	Conversation *Conversation `gorm:"foreignKey:ConversationID" json:"-"`
}

// BeforeCreate hook to generate UUID if not set
func (m *Message) BeforeCreate(tx *gorm.DB) error {
	if m.ID == uuid.Nil {
		m.ID = uuid.New()
	}
	return nil
}

// TableName specifies the table name for Message
func (Message) TableName() string {
	return "messages"
}

// IncomingMessageRequest represents the request to send a message
type IncomingMessageRequest struct {
	Content string `json:"content"`
}

// GenerateMessageRequest represents the request to LLM service
type GenerateMessageRequest struct {
	Prompt string `json:"prompt"`
	Model  string `json:"model,omitempty"`
}

// GenerateMessageResponse represents the response from LLM service
type GenerateMessageResponse struct {
	Response string `json:"response"`
}
