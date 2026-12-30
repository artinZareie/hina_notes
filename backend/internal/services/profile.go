package services

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/artinZareie/hina_notes/backend/internal/dto"
	"github.com/artinZareie/hina_notes/backend/internal/models"
	"gorm.io/gorm"
)

var (
	ErrInvalidTermsVersion = errors.New("terms version does not match current version")
	ErrTermsNotFound       = errors.New("terms of service not found")
	ErrProfileNotFound     = errors.New("learner profile not found")
)

func (s *UserService) GetTermsByVersion(ctx context.Context, version string) (*models.TermsOfService, error) {
	var terms models.TermsOfService
	err := s.db.WithContext(ctx).Where("version = ?", strings.TrimSpace(version)).First(&terms).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrTermsNotFound
		}
		return nil, err
	}
	return &terms, nil
}

func (s *UserService) AcceptConsent(ctx context.Context, userID uint, version, requiredVersion string) (*models.User, error) {
	trimmed := strings.TrimSpace(version)
	if trimmed == "" || trimmed != requiredVersion {
		return nil, ErrInvalidTermsVersion
	}

	now := time.Now().UTC()
	if err := s.db.WithContext(ctx).
		Model(&models.User{}).
		Where("id = ?", userID).
		Updates(map[string]any{
			"terms_accepted_at": &now,
			"terms_version":     trimmed,
		}).Error; err != nil {
		return nil, err
	}

	return s.GetByID(ctx, userID)
}

func (s *UserService) GetLearnerProfile(ctx context.Context, userID uint) (*models.LearnerProfile, error) {
	var profile models.LearnerProfile
	err := s.db.WithContext(ctx).Where("user_id = ?", userID).First(&profile).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrProfileNotFound
		}
		return nil, err
	}
	return &profile, nil
}

func (s *UserService) UpsertLearnerProfile(ctx context.Context, userID uint, req dto.UpsertLearnerProfileRequest) (*models.LearnerProfile, error) {
	level := strings.TrimSpace(req.LearningLevel)
	goals := strings.TrimSpace(req.Goals)
	interests := strings.TrimSpace(req.Interests)
	role := strings.TrimSpace(req.Role)
	background := strings.TrimSpace(req.Background)

	var profile models.LearnerProfile
	err := s.db.WithContext(ctx).Where("user_id = ?", userID).First(&profile).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		profile = models.LearnerProfile{
			UserID:        userID,
			LearningLevel: level,
			Goals:         goals,
			Interests:     interests,
			Role:          role,
			Background:    background,
		}
		if err := s.db.WithContext(ctx).Create(&profile).Error; err != nil {
			return nil, err
		}
		return &profile, nil
	}
	if err != nil {
		return nil, err
	}

	profile.LearningLevel = level
	profile.Goals = goals
	profile.Interests = interests
	profile.Role = role
	profile.Background = background

	if err := s.db.WithContext(ctx).Save(&profile).Error; err != nil {
		return nil, err
	}

	return &profile, nil
}
