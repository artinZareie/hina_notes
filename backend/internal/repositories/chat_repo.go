package repositories

import (
	"context"
	"time"

	"github.com/artinZareie/hina_notes/backend/internal/models"
	"gorm.io/gorm"
)

type ChatRepository struct {
	db *gorm.DB
}

func NewChatRepository(db *gorm.DB) *ChatRepository {
	return &ChatRepository{db: db}
}

func (r *ChatRepository) ListPersonas(ctx context.Context) ([]models.Persona, error) {
	var personas []models.Persona
	err := r.db.WithContext(ctx).Order("id ASC").Find(&personas).Error
	return personas, err
}

func (r *ChatRepository) FindPersonaByID(ctx context.Context, id uint) (*models.Persona, error) {
	var persona models.Persona
	if err := r.db.WithContext(ctx).First(&persona, id).Error; err != nil {
		return nil, err
	}
	return &persona, nil
}

func (r *ChatRepository) ListExplanationStyles(ctx context.Context) ([]models.ExplanationStyle, error) {
	var styles []models.ExplanationStyle
	err := r.db.WithContext(ctx).Order("sort_order ASC, id ASC").Find(&styles).Error
	return styles, err
}

func (r *ChatRepository) CreateChat(ctx context.Context, chat *models.Chat) error {
	return r.db.WithContext(ctx).Create(chat).Error
}

func (r *ChatRepository) ListChatsByUserID(ctx context.Context, userID uint) ([]models.Chat, error) {
	var chats []models.Chat
	err := r.db.WithContext(ctx).
		Preload("Persona").
		Where("user_id = ?", userID).
		Order("updated_at DESC").
		Find(&chats).Error
	return chats, err
}

func (r *ChatRepository) FindChatByIDAndUserID(ctx context.Context, chatID, userID uint) (*models.Chat, error) {
	var chat models.Chat
	if err := r.db.WithContext(ctx).
		Preload("Persona").
		Where("id = ? AND user_id = ?", chatID, userID).
		First(&chat).Error; err != nil {
		return nil, err
	}
	return &chat, nil
}

func (r *ChatRepository) SaveChat(ctx context.Context, chat *models.Chat) error {
	return r.db.WithContext(ctx).Save(chat).Error
}

func (r *ChatRepository) DeleteChatByIDAndUserID(ctx context.Context, chatID, userID uint) (int64, error) {
	var rows int64
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var chat models.Chat
		if err := tx.Where("id = ? AND user_id = ?", chatID, userID).First(&chat).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				return nil
			}
			return err
		}
		if err := tx.Unscoped().Where("chat_id = ?", chat.ID).Delete(&models.Message{}).Error; err != nil {
			return err
		}
		res := tx.Delete(&chat)
		rows = res.RowsAffected
		return res.Error
	})
	return rows, err
}

func (r *ChatRepository) ListMessagesByChatID(ctx context.Context, chatID uint) ([]models.Message, error) {
	var messages []models.Message
	err := r.db.WithContext(ctx).
		Where("chat_id = ?", chatID).
		Order("id ASC").
		Find(&messages).Error
	return messages, err
}

func (r *ChatRepository) CreateMessage(ctx context.Context, msg *models.Message) error {
	return r.db.WithContext(ctx).Create(msg).Error
}

func (r *ChatRepository) FindMessageByIDAndChatID(ctx context.Context, msgID, chatID uint) (*models.Message, error) {
	var msg models.Message
	if err := r.db.WithContext(ctx).Where("id = ? AND chat_id = ?", msgID, chatID).First(&msg).Error; err != nil {
		return nil, err
	}
	return &msg, nil
}

func (r *ChatRepository) SaveMessage(ctx context.Context, msg *models.Message) error {
	return r.db.WithContext(ctx).Save(msg).Error
}

func (r *ChatRepository) TouchChat(ctx context.Context, chatID uint) error {
	return r.db.WithContext(ctx).
		Model(&models.Chat{}).
		Where("id = ?", chatID).
		Update("updated_at", time.Now().UTC()).Error
}
