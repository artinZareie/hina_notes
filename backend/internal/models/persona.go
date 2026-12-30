package models

import "gorm.io/gorm"

type Persona struct {
	gorm.Model
	Slug         string `gorm:"uniqueIndex;not null"`
	Name         string `gorm:"not null"`
	Tagline      string `gorm:"not null;default:''"`
	Description  string `gorm:"type:text;not null;default:''"`
	SystemPrompt string `gorm:"type:text;not null;default:''"`
	AvatarSVG    string `gorm:"type:text;not null;default:''"`
}
