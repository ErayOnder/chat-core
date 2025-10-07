package services

import (
	"strings"

	"github.com/ErayOnder/chat-core/internal/models"
	"github.com/ErayOnder/chat-core/internal/repositories"
	"github.com/google/uuid"
)

type ConversationService interface {
	GetAll() ([]models.Conversation, error)
	GetByID(id uuid.UUID) (*models.Conversation, error)
	GetByIDWithMessages(id uuid.UUID) (*models.Conversation, error)
	Create(title, modelName string, systemPrompt *string) (*models.Conversation, error)
	Update(id uuid.UUID, title *string, isArchived *bool, isPinned *bool) (*models.Conversation, error)
	Delete(id uuid.UUID) error
}

type conversationService struct {
	repo repositories.ConversationRepository
}

func NewConversationService(repo repositories.ConversationRepository) ConversationService {
	return &conversationService{repo: repo}
}

func (s *conversationService) GetAll() ([]models.Conversation, error) {
	return s.repo.FindAll()
}

func (s *conversationService) GetByID(id uuid.UUID) (*models.Conversation, error) {
	return s.repo.FindByID(id)
}

func (s *conversationService) GetByIDWithMessages(id uuid.UUID) (*models.Conversation, error) {
	return s.repo.FindByIDWithMessages(id)
}

func (s *conversationService) Create(title, modelName string, systemPrompt *string) (*models.Conversation, error) {
	// Apply defaults
	if title == "" {
		title = "New Chat"
	}
	if modelName == "" {
		modelName = "llama3.2"
	}

	conversation := &models.Conversation{
		Title:        title,
		ModelName:    modelName,
		SystemPrompt: systemPrompt,
		IsArchived:   false,
		IsPinned:     false,
	}

	err := s.repo.Create(conversation)
	if err != nil {
		return nil, err
	}

	return conversation, nil
}

func (s *conversationService) Update(id uuid.UUID, title *string, isArchived *bool, isPinned *bool) (*models.Conversation, error) {
	conversation, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	// Update only provided fields
	if title != nil {
		conversation.Title = *title
	}
	if isArchived != nil {
		conversation.IsArchived = *isArchived
	}
	if isPinned != nil {
		conversation.IsPinned = *isPinned
	}

	err = s.repo.Update(conversation)
	if err != nil {
		return nil, err
	}

	return conversation, nil
}

func (s *conversationService) Delete(id uuid.UUID) error {
	return s.repo.Delete(id)
}

// GenerateTitle creates a title from content
func GenerateTitle(content string, maxLength int) string {
	if len(content) <= maxLength {
		return content
	}
	return strings.TrimSpace(content[:maxLength]) + "..."
}
