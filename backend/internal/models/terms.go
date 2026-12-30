package models

import (
	"time"

	"gorm.io/gorm"
)

type TermsOfService struct {
	gorm.Model
	Version     string    `gorm:"uniqueIndex;not null"`
	Title       string    `gorm:"not null"`
	Content     string    `gorm:"type:text;not null"`
	EffectiveAt time.Time `gorm:"not null"`
}
