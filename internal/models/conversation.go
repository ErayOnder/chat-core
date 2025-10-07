package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Conversation struct {
	ID           uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Title        string    `gorm:"type:varchar(255);not null" json:"title"`
	ModelName    string    `gorm:"type:varchar(100);default:'llama3.2'" json:"modelName"`
	SystemPrompt *string   `gorm:"type:text" json:"systemPrompt,omitempty"`
	IsArchived   bool      `gorm:"default:false" json:"isArchived"`
	IsPinned     bool      `gorm:"default:false" json:"isPinned"`
	CreatedAt    time.Time `json:"createdAt"`
	UpdatedAt    time.Time `json:"updatedAt"`

	// Relationships
	Messages []Message `gorm:"foreignKey:ConversationID;constraint:OnDelete:CASCADE" json:"messages,omitempty"`
}

// BeforeCreate hook to generate UUID if not set
func (c *Conversation) BeforeCreate(tx *gorm.DB) error {
	if c.ID == uuid.Nil {
		c.ID = uuid.New()
	}
	return nil
}

// TableName specifies the table name for Conversation
func (Conversation) TableName() string {
	return "conversations"
}

// CreateConversationRequest represents the request to create a conversation
type CreateConversationRequest struct {
	Title        string  `json:"title"`
	ModelName    string  `json:"modelName"`
	SystemPrompt *string `json:"systemPrompt,omitempty"`
}

// UpdateConversationRequest represents the request to update a conversation
type UpdateConversationRequest struct {
	Title      *string `json:"title,omitempty"`
	IsArchived *bool   `json:"isArchived,omitempty"`
	IsPinned   *bool   `json:"isPinned,omitempty"`
}
