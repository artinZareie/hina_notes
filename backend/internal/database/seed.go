package database

import (
	"errors"
	"fmt"
	"time"

	"github.com/artinZareie/hina_notes/backend/internal/models"
	"gorm.io/gorm"
)

const defaultTermsContent = `1. Purpose of Hina Notes
Hina Notes is an adaptive learning workspace designed to explain complex topics in styles tailored to your learning profile.

2. Data We Collect
To personalize explanations, we store your account credentials, learning profile (level, goals, interests, role, and background), and saved chat threads in PostgreSQL.

3. Privacy & AI Processing
Before sending user material to external AI providers, sensitive personal identifiers are designed to be redacted with placeholders and restored locally. You should still avoid submitting confidential secrets or regulated data.

4. Account Control & Deletion
You may update your learner profile, enable or disable two-factor authentication, or permanently delete your account and associated data at any time from Account Settings.

5. Updates to These Terms
When these terms are updated to a new version, you will be asked to review and accept the latest version before continuing to use profile and chat features.`

func Seed(db *gorm.DB, termsVersion string) error {
	if termsVersion == "" {
		termsVersion = "1.0.0"
	}

	var existing models.TermsOfService
	err := db.Where("version = ?", termsVersion).First(&existing).Error
	if err == nil {
		return nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return fmt.Errorf("seed terms lookup: %w", err)
	}

	record := models.TermsOfService{
		Version:     termsVersion,
		Title:       "Hina Notes Terms of Service & Privacy Statement",
		Content:     defaultTermsContent,
		EffectiveAt: time.Now().UTC(),
	}

	if err := db.Create(&record).Error; err != nil {
		return fmt.Errorf("seed terms create: %w", err)
	}

	return nil
}
