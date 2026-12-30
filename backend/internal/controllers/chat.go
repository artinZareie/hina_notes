package controllers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/artinZareie/hina_notes/backend/internal/config"
	"github.com/artinZareie/hina_notes/backend/internal/dto"
	"github.com/artinZareie/hina_notes/backend/internal/middlewares"
	"github.com/artinZareie/hina_notes/backend/internal/models"
	"github.com/artinZareie/hina_notes/backend/internal/services"

	"github.com/gin-gonic/gin"
	"github.com/oaswrap/ginopenapi"
	"github.com/oaswrap/spec/option"
)

type ChatController struct {
	cfg *config.Config
	svc *services.ChatService
}

func NewChatController(svc *services.ChatService, cfg *config.Config) *ChatController {
	return &ChatController{
		cfg: cfg,
		svc: svc,
	}
}

func (h *ChatController) RegisterRoutes(rg ginopenapi.Router, authMW *middlewares.AuthMiddleware) {
	rg.GET("/personas", h.ListPersonas).With(
		option.Summary("List available personas"),
		option.Response(http.StatusOK, new(dto.PersonaListResponse)),
	)

	chats := rg.Group("/chats")

	chats.POST("", authMW.RequireAuth(), authMW.RequireConsent(h.cfg.TermsVersion), h.CreateChat).With(
		option.Summary("Create a new chat"),
		option.Security("cookieAuth"),
		option.Request(new(dto.CreateChatRequest)),
		option.Response(http.StatusCreated, new(dto.ChatResponse)),
		option.Response(http.StatusBadRequest, new(dto.ErrorResponse)),
		option.Response(http.StatusForbidden, new(dto.ErrorResponse)),
		option.Response(http.StatusNotFound, new(dto.ErrorResponse)),
		option.Response(http.StatusUnauthorized, new(dto.ErrorResponse)),
	)

	chats.GET("", authMW.RequireAuth(), authMW.RequireConsent(h.cfg.TermsVersion), h.ListChats).With(
		option.Summary("List current user chats"),
		option.Security("cookieAuth"),
		option.Response(http.StatusOK, new(dto.ChatListResponse)),
		option.Response(http.StatusForbidden, new(dto.ErrorResponse)),
		option.Response(http.StatusUnauthorized, new(dto.ErrorResponse)),
	)

	chats.GET("/:id", authMW.RequireAuth(), authMW.RequireConsent(h.cfg.TermsVersion), h.GetChat).With(
		option.Summary("Get a chat by ID"),
		option.Security("cookieAuth"),
		option.Request(new(dto.ChatIDParam)),
		option.Response(http.StatusOK, new(dto.ChatResponse)),
		option.Response(http.StatusForbidden, new(dto.ErrorResponse)),
		option.Response(http.StatusNotFound, new(dto.ErrorResponse)),
		option.Response(http.StatusUnauthorized, new(dto.ErrorResponse)),
	)

	chats.PATCH("/:id", authMW.RequireAuth(), authMW.RequireConsent(h.cfg.TermsVersion), h.UpdateChat).With(
		option.Summary("Update chat title, persona, or explanation style"),
		option.Security("cookieAuth"),
		option.Request(new(dto.UpdateChatRequest)),
		option.Response(http.StatusOK, new(dto.ChatResponse)),
		option.Response(http.StatusBadRequest, new(dto.ErrorResponse)),
		option.Response(http.StatusForbidden, new(dto.ErrorResponse)),
		option.Response(http.StatusNotFound, new(dto.ErrorResponse)),
		option.Response(http.StatusUnauthorized, new(dto.ErrorResponse)),
	)

	chats.DELETE("/:id", authMW.RequireAuth(), authMW.RequireConsent(h.cfg.TermsVersion), h.DeleteChat).With(
		option.Summary("Delete a chat"),
		option.Security("cookieAuth"),
		option.Request(new(dto.DeleteChatRequest)),
		option.Response(http.StatusOK, new(dto.MessageResponse)),
		option.Response(http.StatusForbidden, new(dto.ErrorResponse)),
		option.Response(http.StatusNotFound, new(dto.ErrorResponse)),
		option.Response(http.StatusUnauthorized, new(dto.ErrorResponse)),
	)
}

func (h *ChatController) ListPersonas(c *gin.Context) {
	personas, err := h.svc.ListPersonas(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load personas"})
		return
	}

	out := make([]dto.PersonaResponse, 0, len(personas))
	for _, p := range personas {
		out = append(out, toPersonaResponse(&p))
	}

	c.JSON(http.StatusOK, dto.PersonaListResponse{Personas: out})
}

func (h *ChatController) CreateChat(c *gin.Context) {
	user, ok := middlewares.CurrentUser(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	var req dto.CreateChatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	chat, err := h.svc.CreateChat(c.Request.Context(), user.ID, req)
	if err != nil {
		if errors.Is(err, services.ErrPersonaNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create chat"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"chat": toChatResponse(chat)})
}

func (h *ChatController) ListChats(c *gin.Context) {
	user, ok := middlewares.CurrentUser(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	chats, err := h.svc.ListChats(c.Request.Context(), user.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list chats"})
		return
	}

	out := make([]dto.ChatResponse, 0, len(chats))
	for i := range chats {
		out = append(out, toChatResponse(&chats[i]))
	}

	c.JSON(http.StatusOK, dto.ChatListResponse{Chats: out})
}

func (h *ChatController) GetChat(c *gin.Context) {
	user, ok := middlewares.CurrentUser(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	chatID, err := parseUintParam(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid chat id"})
		return
	}

	chat, err := h.svc.GetChat(c.Request.Context(), user.ID, chatID)
	if err != nil {
		if errors.Is(err, services.ErrChatNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load chat"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"chat": toChatResponse(chat)})
}

func (h *ChatController) UpdateChat(c *gin.Context) {
	user, ok := middlewares.CurrentUser(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	chatID, err := parseUintParam(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid chat id"})
		return
	}

	var req dto.UpdateChatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	chat, err := h.svc.UpdateChat(c.Request.Context(), user.ID, chatID, req)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrChatNotFound), errors.Is(err, services.ErrPersonaNotFound):
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update chat"})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{"chat": toChatResponse(chat)})
}

func (h *ChatController) DeleteChat(c *gin.Context) {
	user, ok := middlewares.CurrentUser(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	chatID, err := parseUintParam(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid chat id"})
		return
	}

	if err := h.svc.DeleteChat(c.Request.Context(), user.ID, chatID); err != nil {
		if errors.Is(err, services.ErrChatNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete chat"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "chat deleted"})
}

func toPersonaResponse(p *models.Persona) dto.PersonaResponse {
	return dto.PersonaResponse{
		ID:          p.ID,
		Slug:        p.Slug,
		Name:        p.Name,
		Tagline:     p.Tagline,
		Description: p.Description,
		AvatarSVG:   p.AvatarSVG,
	}
}

func toChatResponse(chat *models.Chat) dto.ChatResponse {
	return dto.ChatResponse{
		ID:               chat.ID,
		Title:            chat.Title,
		Topic:            chat.Topic,
		ExplanationStyle: chat.ExplanationStyle,
		Persona:          toPersonaResponse(&chat.Persona),
		CreatedAt:        chat.CreatedAt,
		UpdatedAt:        chat.UpdatedAt,
	}
}

func parseUintParam(raw string) (uint, error) {
	parsed, err := strconv.ParseUint(raw, 10, 64)
	if err != nil || parsed == 0 {
		return 0, errors.New("invalid id")
	}
	return uint(parsed), nil
}
