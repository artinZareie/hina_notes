package services

import (
	"context"
	"errors"
	"strings"

	"github.com/artinZareie/hina_notes/backend/internal/dto"
	"github.com/artinZareie/hina_notes/backend/internal/models"
	"gorm.io/gorm"
)

var (
	ErrPersonaNotFound = errors.New("persona not found")
	ErrChatNotFound    = errors.New("chat not found")
)

type ChatService struct {
	db *gorm.DB
}

func NewChatService(db *gorm.DB) *ChatService {
	return &ChatService{db: db}
}

func (s *ChatService) ListPersonas(ctx context.Context) ([]models.Persona, error) {
	var personas []models.Persona
	if err := s.db.WithContext(ctx).Order("id ASC").Find(&personas).Error; err != nil {
		return nil, err
	}
	return personas, nil
}

func (s *ChatService) CreateChat(ctx context.Context, userID uint, req dto.CreateChatRequest) (*models.Chat, error) {
	var persona models.Persona
	if err := s.db.WithContext(ctx).First(&persona, req.PersonaID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrPersonaNotFound
		}
		return nil, err
	}

	topic := strings.TrimSpace(req.Topic)
	style := strings.TrimSpace(req.ExplanationStyle)
	title := strings.TrimSpace(req.Title)
	if title == "" {
		title = deriveTitleFromTopic(topic)
	}

	chat := &models.Chat{
		UserID:           userID,
		PersonaID:        persona.ID,
		Title:            title,
		Topic:            topic,
		ExplanationStyle: style,
	}

	if err := s.db.WithContext(ctx).Create(chat).Error; err != nil {
		return nil, err
	}

	chat.Persona = persona
	return chat, nil
}

func (s *ChatService) ListChats(ctx context.Context, userID uint) ([]models.Chat, error) {
	var chats []models.Chat
	if err := s.db.WithContext(ctx).
		Preload("Persona").
		Where("user_id = ?", userID).
		Order("updated_at DESC").
		Find(&chats).Error; err != nil {
		return nil, err
	}
	return chats, nil
}

func (s *ChatService) GetChat(ctx context.Context, userID, chatID uint) (*models.Chat, error) {
	var chat models.Chat
	err := s.db.WithContext(ctx).
		Preload("Persona").
		Where("id = ? AND user_id = ?", chatID, userID).
		First(&chat).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrChatNotFound
		}
		return nil, err
	}
	return &chat, nil
}

func (s *ChatService) UpdateChat(ctx context.Context, userID, chatID uint, req dto.UpdateChatRequest) (*models.Chat, error) {
	chat, err := s.GetChat(ctx, userID, chatID)
	if err != nil {
		return nil, err
	}

	if req.Title != nil {
		trimmed := strings.TrimSpace(*req.Title)
		if trimmed != "" {
			chat.Title = trimmed
		}
	}

	if req.ExplanationStyle != nil {
		trimmed := strings.TrimSpace(*req.ExplanationStyle)
		if trimmed != "" {
			chat.ExplanationStyle = trimmed
		}
	}

	if req.PersonaID != nil {
		var persona models.Persona
		if err := s.db.WithContext(ctx).First(&persona, *req.PersonaID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, ErrPersonaNotFound
			}
			return nil, err
		}
		chat.PersonaID = persona.ID
		chat.Persona = persona
	}

	if err := s.db.WithContext(ctx).Save(chat).Error; err != nil {
		return nil, err
	}

	return chat, nil
}

func (s *ChatService) DeleteChat(ctx context.Context, userID, chatID uint) error {
	res := s.db.WithContext(ctx).Where("id = ? AND user_id = ?", chatID, userID).Delete(&models.Chat{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrChatNotFound
	}
	return nil
}

func deriveTitleFromTopic(topic string) string {
	runes := []rune(topic)
	if len(runes) <= 60 {
		return topic
	}
	return strings.TrimSpace(string(runes[:60])) + "..."
}
