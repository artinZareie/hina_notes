package dto

import "time"

type TermsInfoResponse struct {
	Version     string    `json:"version"`
	Title       string    `json:"title"`
	Content     string    `json:"content"`
	EffectiveAt time.Time `json:"effective_at"`
}

type AcceptConsentRequest struct {
	CSRFHeader
	Version string `json:"version" binding:"required,min=1,max=32"`
}

type UpsertLearnerProfileRequest struct {
	CSRFHeader
	LearningLevel string `json:"learning_level" binding:"required,min=1,max=64"`
	Goals         string `json:"goals" binding:"max=500"`
	Interests     string `json:"interests" binding:"max=500"`
	Role          string `json:"role" binding:"max=120"`
	Background    string `json:"background" binding:"max=1000"`
}

type LearnerProfileResponse struct {
	UserID        uint      `json:"user_id"`
	LearningLevel string    `json:"learning_level"`
	Goals         string    `json:"goals"`
	Interests     string    `json:"interests"`
	Role          string    `json:"role"`
	Background    string    `json:"background"`
	UpdatedAt     time.Time `json:"updated_at"`
}
