package database

import (
	"embed"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/artinZareie/hina_notes/backend/internal/models"
	"gorm.io/gorm"
)

//go:embed seeds/terms_1.0.0.txt seeds/personas/*.svg
var seedFS embed.FS

type personaSeed struct {
	slug         string
	name         string
	tagline      string
	description  string
	systemPrompt string
	avatarFile   string
}

var defaultPersonas = []personaSeed{
	{
		slug:         "plato",
		name:         "Plato",
		tagline:      "Socratic dialogue & eternal forms",
		description:  "Unpacks ideas through probing questions, vivid allegories, and first-principles reasoning.",
		systemPrompt: "Explain concepts like Plato: use Socratic questioning, clear analogies like the Allegory of the Cave, and build from first principles.",
		avatarFile:   "seeds/personas/plato.svg",
	},
	{
		slug:         "einstein",
		name:         "Albert Einstein",
		tagline:      "Thought experiments & playful intuition",
		description:  "Turns abstract mechanics into visual thought experiments with trains, light beams, and elevators.",
		systemPrompt: "Explain concepts like Albert Einstein: rely on visual thought experiments, physical intuition, and disarming simplicity.",
		avatarFile:   "seeds/personas/einstein.svg",
	},
	{
		slug:         "kissinger",
		name:         "Henry Kissinger",
		tagline:      "Realpolitik & strategic trade-offs",
		description:  "Frames every system as competing incentives, equilibrium, and cold-eyed strategic leverage.",
		systemPrompt: "Explain concepts like Henry Kissinger: analyze structures through balance of power, incentives, constraints, and strategic trade-offs.",
		avatarFile:   "seeds/personas/kissinger.svg",
	},
	{
		slug:         "diogenes",
		name:         "Diogenes of Sinope",
		tagline:      "Blunt cynicism from a barrel",
		description:  "Strips away pretentious jargon with razor-sharp wit and bare-minimum practical truth.",
		systemPrompt: "Explain concepts like Diogenes of Sinope: mock unnecessary jargon, cut straight to the blunt practical core, and keep it memorably direct.",
		avatarFile:   "seeds/personas/diogenes.svg",
	},
	{
		slug:         "feynman",
		name:         "Richard Feynman",
		tagline:      "Zero-jargon curiosity & first principles",
		description:  "Breaks down hard problems from scratch until you can explain them on a napkin.",
		systemPrompt: "Explain concepts like Richard Feynman: avoid empty terminology, build intuition from scratch, and test understanding with concrete examples.",
		avatarFile:   "seeds/personas/feynman.svg",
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

	raw, err := seedFS.ReadFile("seeds/terms_1.0.0.txt")
	if err != nil {
		return fmt.Errorf("read terms seed: %w", err)
	}

	record := models.TermsOfService{
		Version:     termsVersion,
		Title:       "Hina Notes Terms of Service & Privacy Statement",
		Content:     strings.TrimSpace(string(raw)),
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
		err := db.Where("slug = ?", p.slug).First(&existing).Error
		if err == nil {
			continue
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("seed persona %s lookup: %w", p.slug, err)
		}

		svgBytes, err := seedFS.ReadFile(p.avatarFile)
		if err != nil {
			return fmt.Errorf("read persona avatar %s: %w", p.slug, err)
		}

		record := models.Persona{
			Slug:         p.slug,
			Name:         p.name,
			Tagline:      p.tagline,
			Description:  p.description,
			SystemPrompt: p.systemPrompt,
			AvatarSVG:    strings.TrimSpace(string(svgBytes)),
		}
		if err := db.Create(&record).Error; err != nil {
			return fmt.Errorf("seed persona %s create: %w", p.slug, err)
		}
	}
	return nil
}
