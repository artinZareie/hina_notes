package repositories

import (
	"context"
	"time"

	"github.com/artinZareie/hina_notes/backend/internal/models"
	"gorm.io/gorm"
)

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) FindByEmail(ctx context.Context, email string) (*models.User, error) {
	var user models.User
	if err := r.db.WithContext(ctx).Where("email = ?", email).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepository) FindByID(ctx context.Context, id uint) (*models.User, error) {
	var user models.User
	if err := r.db.WithContext(ctx).First(&user, id).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepository) Create(ctx context.Context, user *models.User) error {
	return r.db.WithContext(ctx).Create(user).Error
}

func (r *UserRepository) UpdateName(ctx context.Context, userID uint, name string) error {
	return r.db.WithContext(ctx).
		Model(&models.User{}).
		Where("id = ?", userID).
		Update("name", name).Error
}

func (r *UserRepository) UpdatePassword(ctx context.Context, userID uint, passwordHash string) error {
	return r.db.WithContext(ctx).
		Model(&models.User{}).
		Where("id = ?", userID).
		Update("password", passwordHash).Error
}

func (r *UserRepository) UpdateConsent(ctx context.Context, userID uint, version string, acceptedAt time.Time) error {
	return r.db.WithContext(ctx).
		Model(&models.User{}).
		Where("id = ?", userID).
		Updates(map[string]any{
			"terms_accepted_at": &acceptedAt,
			"terms_version":     version,
		}).Error
}

func (r *UserRepository) EnableTOTP(ctx context.Context, userID uint, encryptedSecret string, hashedCodes []string, enabledAt time.Time) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("user_id = ?", userID).Delete(&models.UserBackupCode{}).Error; err != nil {
			return err
		}

		backupRows := make([]models.UserBackupCode, 0, len(hashedCodes))
		for _, h := range hashedCodes {
			backupRows = append(backupRows, models.UserBackupCode{
				UserID:   userID,
				CodeHash: h,
			})
		}
		if err := tx.Create(&backupRows).Error; err != nil {
			return err
		}

		return tx.Model(&models.User{}).
			Where("id = ?", userID).
			Updates(map[string]any{
				"totp_enabled":          true,
				"totp_secret_encrypted": encryptedSecret,
				"totp_enabled_at":       &enabledAt,
			}).Error
	})
}

func (r *UserRepository) FindUnusedBackupCodes(ctx context.Context, userID uint) ([]models.UserBackupCode, error) {
	var codes []models.UserBackupCode
	err := r.db.WithContext(ctx).
		Where("user_id = ? AND used_at IS NULL", userID).
		Find(&codes).Error
	return codes, err
}

func (r *UserRepository) MarkBackupCodeUsed(ctx context.Context, codeID, userID uint, usedAt time.Time) (int64, error) {
	res := r.db.WithContext(ctx).
		Model(&models.UserBackupCode{}).
		Where("id = ? AND user_id = ? AND used_at IS NULL", codeID, userID).
		Update("used_at", &usedAt)
	return res.RowsAffected, res.Error
}

func (r *UserRepository) DisableTOTP(ctx context.Context, userID uint) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("user_id = ?", userID).Delete(&models.UserBackupCode{}).Error; err != nil {
			return err
		}
		return tx.Model(&models.User{}).
			Where("id = ?", userID).
			Updates(map[string]any{
				"totp_enabled":          false,
				"totp_secret_encrypted": "",
				"totp_enabled_at":       nil,
			}).Error
	})
}

func (r *UserRepository) ReplaceVerificationToken(ctx context.Context, record *models.EmailVerificationToken) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("user_id = ? AND used_at IS NULL", record.UserID).
			Delete(&models.EmailVerificationToken{}).Error; err != nil {
			return err
		}
		return tx.Create(record).Error
	})
}

func (r *UserRepository) ConsumeVerificationToken(ctx context.Context, tokenHash string, now time.Time) (*models.User, error) {
	var verifiedUser models.User
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var tok models.EmailVerificationToken
		if err := tx.Where("token_hash = ? AND used_at IS NULL AND expires_at > ?", tokenHash, now).
			First(&tok).Error; err != nil {
			return err
		}

		res := tx.Model(&models.EmailVerificationToken{}).
			Where("id = ? AND used_at IS NULL", tok.ID).
			Update("used_at", &now)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}

		if err := tx.Model(&models.User{}).
			Where("id = ?", tok.UserID).
			Update("email_verified_at", &now).Error; err != nil {
			return err
		}

		return tx.First(&verifiedUser, tok.UserID).Error
	})
	if err != nil {
		return nil, err
	}
	return &verifiedUser, nil
}

func (r *UserRepository) DeleteCascade(ctx context.Context, userID uint) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Unscoped().Where("user_id = ?", userID).Delete(&models.UserBackupCode{}).Error; err != nil {
			return err
		}
		if err := tx.Unscoped().Where("user_id = ?", userID).Delete(&models.EmailVerificationToken{}).Error; err != nil {
			return err
		}
		if err := tx.Unscoped().Where("user_id = ?", userID).Delete(&models.LearnerProfile{}).Error; err != nil {
			return err
		}
		chatIDs := tx.Unscoped().Model(&models.Chat{}).Select("id").Where("user_id = ?", userID)
		if err := tx.Unscoped().Where("chat_id IN (?)", chatIDs).Delete(&models.Message{}).Error; err != nil {
			return err
		}
		if err := tx.Unscoped().Where("user_id = ?", userID).Delete(&models.Chat{}).Error; err != nil {
			return err
		}
		return tx.Delete(&models.User{}, userID).Error
	})
}
