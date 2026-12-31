package services

import (
	"context"
	"errors"
	"strings"

	"github.com/artinZareie/hina_notes/backend/internal/dto"
	"github.com/artinZareie/hina_notes/backend/internal/models"
	"github.com/artinZareie/hina_notes/backend/internal/repositories"
	"gorm.io/gorm"
)

var (
	ErrPersonaNotFound = errors.New("persona not found")
	ErrChatNotFound    = errors.New("chat not found")
)

type ChatService struct {
	repo *repositories.ChatRepository
}

func NewChatService(repo *repositories.ChatRepository) *ChatService {
	return &ChatService{repo: repo}
}

func (s *ChatService) ListPersonas(ctx context.Context) ([]models.Persona, error) {
	return s.repo.ListPersonas(ctx)
}

func (s *ChatService) CreateChat(ctx context.Context, userID uint, req dto.CreateChatRequest) (*models.Chat, error) {
	persona, err := s.repo.FindPersonaByID(ctx, req.PersonaID)
	if err != nil {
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

	if err := s.repo.CreateChat(ctx, chat); err != nil {
		return nil, err
	}

	chat.Persona = *persona
	return chat, nil
}

func (s *ChatService) ListChats(ctx context.Context, userID uint) ([]models.Chat, error) {
	return s.repo.ListChatsByUserID(ctx, userID)
}

func (s *ChatService) GetChat(ctx context.Context, userID, chatID uint) (*models.Chat, error) {
	chat, err := s.repo.FindChatByIDAndUserID(ctx, chatID, userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrChatNotFound
		}
		return nil, err
	}
	return chat, nil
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
		persona, err := s.repo.FindPersonaByID(ctx, *req.PersonaID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, ErrPersonaNotFound
			}
			return nil, err
		}
		chat.PersonaID = persona.ID
		chat.Persona = *persona
	}

	if err := s.repo.SaveChat(ctx, chat); err != nil {
		return nil, err
	}

	return chat, nil
}

func (s *ChatService) DeleteChat(ctx context.Context, userID, chatID uint) error {
	rows, err := s.repo.DeleteChatByIDAndUserID(ctx, chatID, userID)
	if err != nil {
		return err
	}
	if rows == 0 {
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
