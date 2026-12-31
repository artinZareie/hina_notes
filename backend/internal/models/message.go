package models

import "gorm.io/gorm"

type Message struct {
	gorm.Model
	ChatID   uint   `gorm:"index;not null"`
	ParentID *uint  `gorm:"index"`
	Role     string `gorm:"not null"`
	Content  string `gorm:"type:text;not null"`
}
