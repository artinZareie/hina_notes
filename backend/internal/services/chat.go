package services

import (
	"context"
	"errors"
	"strings"

	"github.com/artinZareie/hina_notes/backend/internal/dto"
	"github.com/artinZareie/hina_notes/backend/internal/llm"
	"github.com/artinZareie/hina_notes/backend/internal/models"
	"github.com/artinZareie/hina_notes/backend/internal/prompts"
	"github.com/artinZareie/hina_notes/backend/internal/repositories"
	"gorm.io/gorm"
)

var (
	ErrPersonaNotFound       = errors.New("persona not found")
	ErrChatNotFound          = errors.New("chat not found")
	ErrParentMessageNotFound = errors.New("parent message not found")
	ErrInvalidRegenTarget    = errors.New("can only regenerate from a user message")
	ErrInvalidContinueTarget = errors.New("can only continue an assistant message")
	ErrEmptyModelResponse    = errors.New("empty response from model")
)

type ChatService struct {
	repo     *repositories.ChatRepository
	profiles *repositories.ProfileRepository
	openai   *llm.OpenAIClient
}

func NewChatService(repo *repositories.ChatRepository, profiles *repositories.ProfileRepository, openai *llm.OpenAIClient) *ChatService {
	return &ChatService{repo: repo, profiles: profiles, openai: openai}
}

func (s *ChatService) ListPersonas(ctx context.Context) ([]models.Persona, error) {
	return s.repo.ListPersonas(ctx)
}

func (s *ChatService) ListExplanationStyles(ctx context.Context) ([]models.ExplanationStyle, error) {
	return s.repo.ListExplanationStyles(ctx)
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

func (s *ChatService) ListMessages(ctx context.Context, userID, chatID uint) ([]models.Message, error) {
	if _, err := s.GetChat(ctx, userID, chatID); err != nil {
		return nil, err
	}
	return s.repo.ListMessagesByChatID(ctx, chatID)
}

func (s *ChatService) StreamMessage(
	ctx context.Context,
	userID, chatID uint,
	parentID *uint,
	content string,
	onDelta func(delta string) error,
) (*models.Message, *models.Message, error) {
	chat, err := s.GetChat(ctx, userID, chatID)
	if err != nil {
		return nil, nil, err
	}

	if parentID != nil {
		if _, err := s.repo.FindMessageByIDAndChatID(ctx, *parentID, chat.ID); err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, nil, ErrParentMessageNotFound
			}
			return nil, nil, err
		}
	}

	trimmed := strings.TrimSpace(content)
	if trimmed == "" {
		return nil, nil, errors.New("message content cannot be empty")
	}

	userMsg := &models.Message{
		ChatID:   chat.ID,
		ParentID: parentID,
		Role:     "user",
		Content:  trimmed,
	}
	if err := s.repo.CreateMessage(ctx, userMsg); err != nil {
		return nil, nil, err
	}

	assistantMsg, err := s.generateAssistantReply(ctx, userID, chat, userMsg.ID, false, onDelta)
	if err != nil {
		return userMsg, nil, err
	}

	return userMsg, assistantMsg, nil
}

func (s *ChatService) RegenerateMessage(
	ctx context.Context,
	userID, chatID, userMessageID uint,
	differentAngle bool,
	onDelta func(delta string) error,
) (*models.Message, error) {
	chat, err := s.GetChat(ctx, userID, chatID)
	if err != nil {
		return nil, err
	}

	target, err := s.repo.FindMessageByIDAndChatID(ctx, userMessageID, chat.ID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrParentMessageNotFound
		}
		return nil, err
	}
	if target.Role != "user" {
		return nil, ErrInvalidRegenTarget
	}

	return s.generateAssistantReply(ctx, userID, chat, target.ID, differentAngle, onDelta)
}

func (s *ChatService) ContinueMessage(
	ctx context.Context,
	userID, chatID, assistantMessageID uint,
	onDelta func(delta string) error,
) (*models.Message, error) {
	chat, err := s.GetChat(ctx, userID, chatID)
	if err != nil {
		return nil, err
	}

	target, err := s.repo.FindMessageByIDAndChatID(ctx, assistantMessageID, chat.ID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrParentMessageNotFound
		}
		return nil, err
	}
	if target.Role != "assistant" {
		return nil, ErrInvalidContinueTarget
	}

	allMessages, err := s.repo.ListMessagesByChatID(ctx, chat.ID)
	if err != nil {
		return nil, err
	}

	branchHistory := buildBranchHistory(allMessages, target.ID)
	llmMessages := make([]llm.ChatMessage, 0, len(branchHistory)+1)
	for _, m := range branchHistory {
		llmMessages = append(llmMessages, llm.ChatMessage{
			Role:    m.Role,
			Content: m.Content,
		})
	}
	llmMessages = append(llmMessages, llm.ChatMessage{
		Role:    "user",
		Content: prompts.ContinueInstruction(),
	})

	var profile *models.LearnerProfile
	if s.profiles != nil {
		if p, err := s.profiles.FindLearnerProfileByUserID(ctx, userID); err == nil {
			profile = p
		}
	}

	systemPrompt, err := buildSystemPrompt(chat, profile)
	if err != nil {
		return nil, err
	}

	continuation, streamErr := s.openai.StreamCompletion(ctx, llm.StreamRequest{
		SystemPrompt: systemPrompt,
		Messages:     llmMessages,
	}, onDelta)
	if streamErr != nil {
		if (errors.Is(streamErr, context.Canceled) || ctx.Err() != nil) && strings.TrimSpace(continuation) != "" {
			bg := context.WithoutCancel(ctx)
			target.Content += continuation
			_ = s.repo.SaveMessage(bg, target)
			_ = s.repo.TouchChat(bg, chat.ID)
		}
		return nil, streamErr
	}

	if strings.TrimSpace(continuation) == "" {
		return nil, ErrEmptyModelResponse
	}

	target.Content += continuation
	if err := s.repo.SaveMessage(ctx, target); err != nil {
		return nil, err
	}
	_ = s.repo.TouchChat(ctx, chat.ID)

	return target, nil
}

func (s *ChatService) generateAssistantReply(
	ctx context.Context,
	userID uint,
	chat *models.Chat,
	userMsgID uint,
	differentAngle bool,
	onDelta func(delta string) error,
) (*models.Message, error) {
	allMessages, err := s.repo.ListMessagesByChatID(ctx, chat.ID)
	if err != nil {
		return nil, err
	}

	branchHistory := buildBranchHistory(allMessages, userMsgID)
	llmMessages := make([]llm.ChatMessage, 0, len(branchHistory)+1)
	for _, m := range branchHistory {
		llmMessages = append(llmMessages, llm.ChatMessage{
			Role:    m.Role,
			Content: m.Content,
		})
	}
	if differentAngle {
		llmMessages = append(llmMessages, llm.ChatMessage{
			Role:    "user",
			Content: prompts.RegenerateAngleInstruction(),
		})
	}

	var profile *models.LearnerProfile
	if s.profiles != nil {
		if p, err := s.profiles.FindLearnerProfileByUserID(ctx, userID); err == nil {
			profile = p
		}
	}

	systemPrompt, err := buildSystemPrompt(chat, profile)
	if err != nil {
		return nil, err
	}
	fullReply, streamErr := s.openai.StreamCompletion(ctx, llm.StreamRequest{
		SystemPrompt: systemPrompt,
		Messages:     llmMessages,
	}, onDelta)
	if streamErr != nil {
		if (errors.Is(streamErr, context.Canceled) || ctx.Err() != nil) && strings.TrimSpace(fullReply) != "" {
			bg := context.WithoutCancel(ctx)
			partial := &models.Message{
				ChatID:   chat.ID,
				ParentID: &userMsgID,
				Role:     "assistant",
				Content:  fullReply,
			}
			_ = s.repo.CreateMessage(bg, partial)
			_ = s.repo.TouchChat(bg, chat.ID)
		}
		return nil, streamErr
	}

	if strings.TrimSpace(fullReply) == "" {
		return nil, ErrEmptyModelResponse
	}

	assistantMsg := &models.Message{
		ChatID:   chat.ID,
		ParentID: &userMsgID,
		Role:     "assistant",
		Content:  fullReply,
	}
	if err := s.repo.CreateMessage(ctx, assistantMsg); err != nil {
		return nil, err
	}
	_ = s.repo.TouchChat(ctx, chat.ID)

	return assistantMsg, nil
}

func buildSystemPrompt(chat *models.Chat, profile *models.LearnerProfile) (string, error) {
	data := prompts.SystemPromptData{
		PersonaName:         chat.Persona.Name,
		PersonaSystemPrompt: chat.Persona.SystemPrompt,
		Topic:               chat.Topic,
		ExplanationStyle:    chat.ExplanationStyle,
	}

	if profile != nil {
		data.HasProfile = profile.Role != "" ||
			profile.LearningLevel != "" ||
			profile.Goals != "" ||
			profile.Interests != "" ||
			profile.Background != ""
		data.Role = profile.Role
		data.LearningLevel = profile.LearningLevel
		data.Goals = profile.Goals
		data.Interests = profile.Interests
		data.Background = profile.Background
	}

	return prompts.BuildSystemPrompt(data)
}

func buildBranchHistory(all []models.Message, leafID uint) []models.Message {
	byID := make(map[uint]models.Message, len(all))
	for _, m := range all {
		byID[m.ID] = m
	}

	var reversed []models.Message
	currID := leafID
	for {
		msg, ok := byID[currID]
		if !ok {
			break
		}
		reversed = append(reversed, msg)
		if msg.ParentID == nil {
			break
		}
		currID = *msg.ParentID
	}

	for i, j := 0, len(reversed)-1; i < j; i, j = i+1, j-1 {
		reversed[i], reversed[j] = reversed[j], reversed[i]
	}

	return reversed
}

func deriveTitleFromTopic(topic string) string {
	runes := []rune(topic)
	if len(runes) <= 60 {
		return topic
	}
	return strings.TrimSpace(string(runes[:60])) + "..."
}
