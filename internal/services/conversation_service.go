package services

import (
	"strings"

	"github.com/ErayOnder/chat-core/internal/models"
	"github.com/ErayOnder/chat-core/internal/repositories"
	"github.com/google/uuid"
)

type ConversationService interface {
	GetAll() ([]models.Conversation, error)
	GetByIDWithMessages(id uuid.UUID) (*models.Conversation, error)
	Create() (*models.Conversation, error)
	Delete(id uuid.UUID) error
}

type conversationService struct {
	repo repositories.ConversationRepository
}

func NewConversationService(repo repositories.ConversationRepository) ConversationService {
	return &conversationService{repo: repo}
}

func (s *conversationService) Create() (*models.Conversation, error) {
	conversation := &models.Conversation{
		Title:     "New Chat",
		ModelName: "gemini-2.5-flash",
	}

	err := s.repo.Create(conversation)
	if err != nil {
		return nil, err
	}

	return conversation, nil
}

func (s *conversationService) GetAll() ([]models.Conversation, error) {
	return s.repo.FindAll()
}

func (s *conversationService) GetByIDWithMessages(id uuid.UUID) (*models.Conversation, error) {
	return s.repo.FindByIDWithMessages(id)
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
