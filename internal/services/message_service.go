package services

import (
	"errors"
	"time"

	"github.com/ErayOnder/chat-core/internal/clients"
	"github.com/ErayOnder/chat-core/internal/models"
	"github.com/ErayOnder/chat-core/internal/repositories"
	"github.com/google/uuid"
)

type MessageService interface {
	GetByConversationID(conversationID uuid.UUID) ([]models.Message, error)
	GetByID(id uuid.UUID) (*models.Message, error)
	SendMessage(conversationID uuid.UUID, userContent string) (*models.MessagePairResponse, error)
	Delete(id uuid.UUID) error
}

type messageService struct {
	messageRepo      repositories.MessageRepository
	conversationRepo repositories.ConversationRepository
	llmClient        clients.LLMClient
}

func NewMessageService(messageRepo repositories.MessageRepository, conversationRepo repositories.ConversationRepository, llmClient clients.LLMClient) MessageService {
	return &messageService{
		messageRepo:      messageRepo,
		conversationRepo: conversationRepo,
		llmClient:        llmClient,
	}
}

func (s *messageService) GetByConversationID(conversationID uuid.UUID) ([]models.Message, error) {
	return s.messageRepo.FindByConversationID(conversationID)
}

func (s *messageService) GetByID(id uuid.UUID) (*models.Message, error) {
	return s.messageRepo.FindByID(id)
}

func (s *messageService) Delete(id uuid.UUID) error {
	return s.messageRepo.Delete(id)
}

// SendMessage creates a user message, calls LLM, and saves the assistant response
func (s *messageService) SendMessage(conversationID uuid.UUID, userContent string) (*models.MessagePairResponse, error) {
	// Verify conversation exists and get model name
	conversation, err := s.conversationRepo.FindByID(conversationID)
	if err != nil {
		return nil, err
	}

	// Validate user content
	if userContent == "" {
		return nil, errors.New("content cannot be empty")
	}

	// Step 1: Save user message
	userMessage := &models.Message{
		ConversationID: conversationID,
		Role:           models.RoleUser,
		Content:        userContent,
	}

	err = s.messageRepo.Create(userMessage)
	if err != nil {
		return nil, err
	}

	// Auto-generate title from first user message
	if conversation.Title == "New Chat" {
		generatedTitle := GenerateTitle(userContent, 50)
		conversation.Title = generatedTitle
		_ = s.conversationRepo.Update(conversation)
	}

	// Step 2: Call LLM service
	startTime := time.Now()
	llmResponse, err := s.llmClient.Generate(userContent, conversation.ModelName)
	if err != nil {
		return nil, err
	}
	responseTime := int(time.Since(startTime).Milliseconds())

	// Step 3: Save assistant message
	assistantMessage := &models.Message{
		ConversationID: conversationID,
		Role:           models.RoleAssistant,
		Content:        llmResponse,
		ResponseTimeMs: &responseTime,
	}

	err = s.messageRepo.Create(assistantMessage)
	if err != nil {
		return nil, err
	}

	return &models.MessagePairResponse{
		UserMessage:      userMessage,
		AssistantMessage: assistantMessage,
		ConversationID:   conversationID,
	}, nil
}
