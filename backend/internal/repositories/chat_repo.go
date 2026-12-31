package repositories

import (
	"context"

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
	res := r.db.WithContext(ctx).Where("id = ? AND user_id = ?", chatID, userID).Delete(&models.Chat{})
	return res.RowsAffected, res.Error
}
