package repositories

import (
	"context"

	"github.com/artinZareie/hina_notes/backend/internal/models"
	"gorm.io/gorm"
)

type ProfileRepository struct {
	db *gorm.DB
}

func NewProfileRepository(db *gorm.DB) *ProfileRepository {
	return &ProfileRepository{db: db}
}

func (r *ProfileRepository) FindTermsByVersion(ctx context.Context, version string) (*models.TermsOfService, error) {
	var terms models.TermsOfService
	if err := r.db.WithContext(ctx).Where("version = ?", version).First(&terms).Error; err != nil {
		return nil, err
	}
	return &terms, nil
}

func (r *ProfileRepository) FindLearnerProfileByUserID(ctx context.Context, userID uint) (*models.LearnerProfile, error) {
	var profile models.LearnerProfile
	if err := r.db.WithContext(ctx).Where("user_id = ?", userID).First(&profile).Error; err != nil {
		return nil, err
	}
	return &profile, nil
}

func (r *ProfileRepository) CreateLearnerProfile(ctx context.Context, profile *models.LearnerProfile) error {
	return r.db.WithContext(ctx).Create(profile).Error
}

func (r *ProfileRepository) SaveLearnerProfile(ctx context.Context, profile *models.LearnerProfile) error {
	return r.db.WithContext(ctx).Save(profile).Error
}
