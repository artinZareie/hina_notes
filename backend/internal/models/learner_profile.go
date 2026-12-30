package models

import "gorm.io/gorm"

type LearnerProfile struct {
	gorm.Model
	UserID        uint   `gorm:"uniqueIndex;not null"`
	LearningLevel string `gorm:"column:learning_level;not null;default:''"`
	Goals         string `gorm:"column:goals;not null;default:''"`
	Interests     string `gorm:"column:interests;not null;default:''"`
	Role          string `gorm:"column:role;not null;default:''"`
	Background    string `gorm:"column:background;not null;default:''"`
}
