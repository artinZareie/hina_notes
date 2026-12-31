package models

import "gorm.io/gorm"

type ExplanationStyle struct {
	gorm.Model
	Slug      string `gorm:"uniqueIndex;not null"`
	Label     string `gorm:"not null"`
	Prompt    string `gorm:"type:text;not null"`
	SortOrder int    `gorm:"not null;default:0"`
}
