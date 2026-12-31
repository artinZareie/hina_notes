package dto

import "time"

type ChatIDParam struct {
	ID uint `path:"id" required:"true"`
}

type PersonaResponse struct {
	ID          uint   `json:"id"`
	Slug        string `json:"slug"`
	Name        string `json:"name"`
	Tagline     string `json:"tagline"`
	Description string `json:"description"`
	AvatarSVG   string `json:"avatar_svg"`
}

type PersonaListResponse struct {
	Personas []PersonaResponse `json:"personas"`
}

type ExplanationStyleResponse struct {
	ID     uint   `json:"id"`
	Slug   string `json:"slug"`
	Label  string `json:"label"`
	Prompt string `json:"prompt"`
}

type ExplanationStyleListResponse struct {
	Styles []ExplanationStyleResponse `json:"styles"`
}

type CreateChatRequest struct {
	CSRFHeader
	Title            string `json:"title" binding:"max=160"`
	Topic            string `json:"topic" binding:"required,min=1,max=2000"`
	PersonaID        uint   `json:"persona_id" binding:"required,min=1"`
	ExplanationStyle string `json:"explanation_style" binding:"required,min=1,max=500"`
}

type UpdateChatRequest struct {
	ChatIDParam
	CSRFHeader
	Title            *string `json:"title,omitempty" binding:"omitempty,min=1,max=160"`
	PersonaID        *uint   `json:"persona_id,omitempty" binding:"omitempty,min=1"`
	ExplanationStyle *string `json:"explanation_style,omitempty" binding:"omitempty,min=1,max=500"`
}

type DeleteChatRequest struct {
	ChatIDParam
	CSRFHeader
}

type SendMessageRequest struct {
	ChatIDParam
	CSRFHeader
	ParentID *uint  `json:"parent_id,omitempty"`
	Content  string `json:"content" binding:"required,min=1,max=4000"`
}

type RegenerateMessageRequest struct {
	ChatIDParam
	CSRFHeader
	UserMessageID  uint `json:"user_message_id" binding:"required,min=1"`
	DifferentAngle bool `json:"different_angle,omitempty"`
}

type ContinueMessageRequest struct {
	ChatIDParam
	CSRFHeader
	AssistantMessageID uint `json:"assistant_message_id" binding:"required,min=1"`
}

type ChatMessageResponse struct {
	ID        uint      `json:"id"`
	ChatID    uint      `json:"chat_id"`
	ParentID  *uint     `json:"parent_id"`
	Role      string    `json:"role"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
}

type ChatMessageListResponse struct {
	Messages []ChatMessageResponse `json:"messages"`
}

type ChatResponse struct {
	ID               uint            `json:"id"`
	Title            string          `json:"title"`
	Topic            string          `json:"topic"`
	ExplanationStyle string          `json:"explanation_style"`
	Persona          PersonaResponse `json:"persona"`
	CreatedAt        time.Time       `json:"created_at"`
	UpdatedAt        time.Time       `json:"updated_at"`
}

type ChatListResponse struct {
	Chats []ChatResponse `json:"chats"`
}
