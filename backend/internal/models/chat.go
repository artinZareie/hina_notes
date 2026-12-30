package models

import "gorm.io/gorm"

type Chat struct {
	gorm.Model
	UserID           uint    `gorm:"index;not null"`
	PersonaID        uint    `gorm:"index;not null"`
	Persona          Persona `gorm:"foreignKey:PersonaID"`
	Title            string  `gorm:"not null"`
	Topic            string  `gorm:"type:text;not null"`
	ExplanationStyle string  `gorm:"type:text;not null"`
}
