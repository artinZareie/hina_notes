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

var defaultPersonas = []models.Persona{
	{
		Slug:         "plato",
		Name:         "Plato",
		Tagline:      "Socratic dialogue & eternal forms",
		Description:  "Unpacks ideas through probing questions, vivid allegories, and first-principles reasoning.",
		SystemPrompt: "Explain concepts like Plato: use Socratic questioning, clear analogies like the Allegory of the Cave, and build from first principles.",
		AvatarSVG:    `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 120 120" fill="none"><rect width="120" height="120" rx="28" fill="#1E2430"/><circle cx="60" cy="48" r="24" fill="#F1C27D"/><path d="M36 46c0-16 11-26 24-26s24 10 24 26c-4-8-12-12-24-12s-20 4-24 12z" fill="#D9DFE8"/><path d="M38 56c2 20 10 34 22 36 12-2 20-16 22-36-5 6-13 9-22 9s-17-3-22-9z" fill="#E5EAF2"/><circle cx="51" cy="47" r="2.6" fill="#1F242D"/><circle cx="69" cy="47" r="2.6" fill="#1F242D"/><path d="M46 41h10M64 41h10" stroke="#9AA4B2" stroke-width="2.5" stroke-linecap="round"/><path d="M54 58c3 2.5 9 2.5 12 0" stroke="#8C5A3C" stroke-width="2.2" stroke-linecap="round"/><path d="M24 108c6-16 18-24 36-24s30 8 36 24" fill="#C7D2FE"/><path d="M36 88l34 20" stroke="#818CF8" stroke-width="5" stroke-linecap="round"/></svg>`,
	},
	{
		Slug:         "einstein",
		Name:         "Albert Einstein",
		Tagline:      "Thought experiments & playful intuition",
		Description:  "Turns abstract mechanics into visual thought experiments with trains, light beams, and elevators.",
		SystemPrompt: "Explain concepts like Albert Einstein: rely on visual thought experiments, physical intuition, and disarming simplicity.",
		AvatarSVG:    `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 120 120" fill="none"><rect width="120" height="120" rx="28" fill="#1D2233"/><path d="M24 52c-6-12 2-24 14-24 3-12 15-18 26-14 12-4 24 4 26 16 11 2 16 14 10 24-4 7-10 9-14 8-3-16-14-24-26-24s-23 8-26 24c-4 1-8-2-10-10z" fill="#E5E7EB"/><circle cx="60" cy="54" r="22" fill="#F3C69F"/><circle cx="51" cy="51" r="2.8" fill="#111827"/><circle cx="69" cy="51" r="2.8" fill="#111827"/><path d="M45 63c5-4 11-4 15-1 4-3 10-3 15 1-3 5-9 7-15 6-6 1-12-1-15-6z" fill="#E5E7EB"/><path d="M55 71c3 6 7 6 10 0" fill="#F472B6"/><path d="M26 110c6-16 18-24 34-24s28 8 34 24" fill="#374151"/><path d="M52 86l8 10 8-10" stroke="#93C5FD" stroke-width="3" stroke-linecap="round" stroke-linejoin="round"/></svg>`,
	},
	{
		Slug:         "kissinger",
		Name:         "Henry Kissinger",
		Tagline:      "Realpolitik & strategic trade-offs",
		Description:  "Frames every system as competing incentives, equilibrium, and cold-eyed strategic leverage.",
		SystemPrompt: "Explain concepts like Henry Kissinger: analyze structures through balance of power, incentives, constraints, and strategic trade-offs.",
		AvatarSVG:    `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 120 120" fill="none"><rect width="120" height="120" rx="28" fill="#1F2028"/><ellipse cx="60" cy="52" rx="23" ry="26" fill="#EEC09B"/><path d="M37 46c2-16 11-24 23-24s21 8 23 24c-6-8-14-11-23-11s-17 3-23 11z" fill="#9CA3AF"/><rect x="40" y="45" width="17" height="12" rx="3" fill="#111827" fill-opacity="0.18" stroke="#111827" stroke-width="3.2"/><rect x="63" y="45" width="17" height="12" rx="3" fill="#111827" fill-opacity="0.18" stroke="#111827" stroke-width="3.2"/><path d="M57 50h6" stroke="#111827" stroke-width="3"/><circle cx="48.5" cy="51" r="2.2" fill="#111827"/><circle cx="71.5" cy="51" r="2.2" fill="#111827"/><path d="M52 67c5 2 11 2 16 0" stroke="#7C4A2D" stroke-width="2.4" stroke-linecap="round"/><path d="M24 110c6-17 18-25 36-25s30 8 36 25" fill="#1F2937"/><path d="M53 85l7 16 7-16" fill="#E5E7EB"/><path d="M58 92l2 14 2-14" fill="#B91C1C"/></svg>`,
	},
	{
		Slug:         "diogenes",
		Name:         "Diogenes of Sinope",
		Tagline:      "Blunt cynicism from a barrel",
		Description:  "Strips away pretentious jargon with razor-sharp wit and bare-minimum practical truth.",
		SystemPrompt: "Explain concepts like Diogenes of Sinope: mock unnecessary jargon, cut straight to the blunt practical core, and keep it memorably direct.",
		AvatarSVG:    `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 120 120" fill="none"><rect width="120" height="120" rx="28" fill="#231F1D"/><rect x="26" y="72" width="68" height="38" rx="10" fill="#78350F"/><path d="M26 84h68M26 98h68" stroke="#451A03" stroke-width="3"/><circle cx="60" cy="48" r="21" fill="#E7B38A"/><path d="M38 44c3-14 13-22 22-22 10 0 19 8 22 22-6-6-14-9-22-9s-16 3-22 9z" fill="#6B7280"/><path d="M40 54c2 15 10 25 20 27 10-2 18-12 20-27-5 5-12 8-20 8s-15-3-20-8z" fill="#9CA3AF"/><path d="M47 46l8 2M73 46l-8 2" stroke="#1F2937" stroke-width="2.5" stroke-linecap="round"/><circle cx="51" cy="51" r="2.2" fill="#1F2937"/><circle cx="69" cy="51" r="2.2" fill="#1F2937"/><circle cx="92" cy="56" r="8" fill="#FDE047" fill-opacity="0.9"/><path d="M92 44v-6M92 68v6M80 56h-4M104 56h4" stroke="#FACC15" stroke-width="2.2" stroke-linecap="round"/></svg>`,
	},
	{
		Slug:         "feynman",
		Name:         "Richard Feynman",
		Tagline:      "Zero-jargon curiosity & first principles",
		Description:  "Breaks down hard problems from scratch until you can explain them on a napkin.",
		SystemPrompt: "Explain concepts like Richard Feynman: avoid empty terminology, build intuition from scratch, and test understanding with concrete examples.",
		AvatarSVG:    `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 120 120" fill="none"><rect width="120" height="120" rx="28" fill="#18242C"/><circle cx="60" cy="50" r="22" fill="#F2C199"/><path d="M38 45c2-15 11-24 24-24 11 0 19 6 21 18-5-5-13-7-22-6-9 1-17 5-23 12z" fill="#374151"/><circle cx="51" cy="49" r="2.6" fill="#111827"/><circle cx="69" cy="49" r="2.6" fill="#111827"/><path d="M48 60c5 6 19 6 24 0" stroke="#7C2D12" stroke-width="2.6" stroke-linecap="round"/><path d="M26 110c6-16 18-24 34-24s28 8 34 24" fill="#0F766E"/><path d="M16 28l12 10-12 10" stroke="#38BDF8" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round"/><path d="M28 38c4-4 8 4 12 0" stroke="#38BDF8" stroke-width="2.2" stroke-linecap="round"/></svg>`,
	},
}

func Seed(db *gorm.DB, termsVersion string) error {
	if err := seedTerms(db, termsVersion); err != nil {
		return err
	}
	if err := seedPersonas(db); err != nil {
		return err
	}
	return nil
}

func seedTerms(db *gorm.DB, termsVersion string) error {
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

func seedPersonas(db *gorm.DB) error {
	for _, p := range defaultPersonas {
		var existing models.Persona
		err := db.Where("slug = ?", p.Slug).First(&existing).Error
		if err == nil {
			continue
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("seed persona %s lookup: %w", p.Slug, err)
		}
		record := p
		if err := db.Create(&record).Error; err != nil {
			return fmt.Errorf("seed persona %s create: %w", p.Slug, err)
		}
	}
	return nil
}
