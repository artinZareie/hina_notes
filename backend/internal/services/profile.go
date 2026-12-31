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
	terms, err := s.profiles.FindTermsByVersion(ctx, strings.TrimSpace(version))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrTermsNotFound
		}
		return nil, err
	}
	return terms, nil
}

func (s *UserService) AcceptConsent(ctx context.Context, userID uint, version, requiredVersion string) (*models.User, error) {
	trimmed := strings.TrimSpace(version)
	if trimmed == "" || trimmed != requiredVersion {
		return nil, ErrInvalidTermsVersion
	}

	if err := s.users.UpdateConsent(ctx, userID, trimmed, time.Now().UTC()); err != nil {
		return nil, err
	}

	return s.GetByID(ctx, userID)
}

func (s *UserService) GetLearnerProfile(ctx context.Context, userID uint) (*models.LearnerProfile, error) {
	profile, err := s.profiles.FindLearnerProfileByUserID(ctx, userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrProfileNotFound
		}
		return nil, err
	}
	return profile, nil
}

func (s *UserService) UpsertLearnerProfile(ctx context.Context, userID uint, req dto.UpsertLearnerProfileRequest) (*models.LearnerProfile, error) {
	level := strings.TrimSpace(req.LearningLevel)
	goals := strings.TrimSpace(req.Goals)
	interests := strings.TrimSpace(req.Interests)
	role := strings.TrimSpace(req.Role)
	background := strings.TrimSpace(req.Background)

	profile, err := s.profiles.FindLearnerProfileByUserID(ctx, userID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		created := &models.LearnerProfile{
			UserID:        userID,
			LearningLevel: level,
			Goals:         goals,
			Interests:     interests,
			Role:          role,
			Background:    background,
		}
		if err := s.profiles.CreateLearnerProfile(ctx, created); err != nil {
			return nil, err
		}
		return created, nil
	}
	if err != nil {
		return nil, err
	}

	profile.LearningLevel = level
	profile.Goals = goals
	profile.Interests = interests
	profile.Role = role
	profile.Background = background

	if err := s.profiles.SaveLearnerProfile(ctx, profile); err != nil {
		return nil, err
	}

	return profile, nil
}
