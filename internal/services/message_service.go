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
	SendMessage(conversationID uuid.UUID, userContent string) (*models.Message, error)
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

// SendMessage creates a user message, calls LLM, and saves the bot response
func (s *messageService) SendMessage(conversationID uuid.UUID, userContent string) (*models.Message, error) {
	// Validate user content
	if userContent == "" {
		return nil, errors.New("content cannot be empty")
	}

	// Verify conversation exists and get model name
	conversation, err := s.conversationRepo.FindByID(conversationID)
	if err != nil {
		return nil, err
	}

	// Step 1: Save user message
	userMessage := &models.Message{
		ConversationID: conversationID,
		Role:           models.RoleUser,
		ResponseTimeMs: nil,
		Content:        userContent,
	}

	err = s.messageRepo.Create(userMessage)
	if err != nil {
		return nil, err
	}

	// Potential bug: what happens when the title is entered as "New Chat" later when title rename feature is enabled?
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

	// Step 3: Save bot message
	botMessage := &models.Message{
		ConversationID: conversationID,
		Role:           models.RoleBot,
		Content:        llmResponse,
		ResponseTimeMs: &responseTime,
	}

	err = s.messageRepo.Create(botMessage)
	if err != nil {
		return nil, err
	}

	return botMessage, nil
}
