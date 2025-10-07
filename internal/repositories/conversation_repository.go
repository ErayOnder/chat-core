package repositories

import (
	"github.com/ErayOnder/chat-core/internal/models"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ConversationRepository interface {
	FindAll() ([]models.Conversation, error)
	FindByID(id uuid.UUID) (*models.Conversation, error)
	FindByIDWithMessages(id uuid.UUID) (*models.Conversation, error)
	Create(conversation *models.Conversation) error
	Update(conversation *models.Conversation) error
	Delete(id uuid.UUID) error
}

type conversationRepository struct {
	db *gorm.DB
}

func NewConversationRepository(db *gorm.DB) ConversationRepository {
	return &conversationRepository{db: db}
}

func (r *conversationRepository) FindAll() ([]models.Conversation, error) {
	var conversations []models.Conversation
	err := r.db.Order("created_at DESC").Find(&conversations).Error
	return conversations, err
}

func (r *conversationRepository) FindByID(id uuid.UUID) (*models.Conversation, error) {
	var conversation models.Conversation
	err := r.db.First(&conversation, id).Error
	if err != nil {
		return nil, err
	}
	return &conversation, nil
}

func (r *conversationRepository) FindByIDWithMessages(id uuid.UUID) (*models.Conversation, error) {
	var conversation models.Conversation
	err := r.db.Preload("Messages").First(&conversation, id).Error
	if err != nil {
		return nil, err
	}
	return &conversation, nil
}

func (r *conversationRepository) Create(conversation *models.Conversation) error {
	return r.db.Create(conversation).Error
}

func (r *conversationRepository) Update(conversation *models.Conversation) error {
	return r.db.Save(conversation).Error
}

func (r *conversationRepository) Delete(id uuid.UUID) error {
	result := r.db.Delete(&models.Conversation{}, id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}
