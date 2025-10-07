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
	RoleSystem    MessageRole = "system"
)

type Message struct {
	ID             uuid.UUID   `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	ConversationID uuid.UUID   `gorm:"type:uuid;not null;index" json:"conversationId"`
	Role           MessageRole `gorm:"type:varchar(20);not null" json:"role"`
	Content        string      `gorm:"type:text;not null" json:"content"`
	TokenCount     *int        `gorm:"type:integer" json:"tokenCount,omitempty"`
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

// SendMessageRequest represents the request to send a message
type SendMessageRequest struct {
	Content string `json:"content"`
}

// MessagePairResponse represents the response containing both user and assistant messages
type MessagePairResponse struct {
	UserMessage      *Message  `json:"userMessage"`
	AssistantMessage *Message  `json:"assistantMessage"`
	ConversationID   uuid.UUID `json:"conversationId"`
}

// GenerateRequest represents the request to LLM service
type GenerateRequest struct {
	Prompt string `json:"prompt"`
	Model  string `json:"model,omitempty"`
}

// GenerateResponse represents the response from LLM service
type GenerateResponse struct {
	Response string `json:"response"`
	Model    string `json:"model,omitempty"`
}
