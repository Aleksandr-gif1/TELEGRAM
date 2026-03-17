package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"telegram-clone/internal/models"
	"telegram-clone/internal/services"
)

// ChatHandler обработчики для чатов
type ChatHandler struct {
	chatService    *services.ChatService
	messageService *services.MessageService
}

func NewChatHandler(chatService *services.ChatService, messageService *services.MessageService) *ChatHandler {
	return &ChatHandler{
		chatService:    chatService,
		messageService: messageService,
	}
}

// GetChats godoc
// @Summary Получить все чаты пользователя
// @Tags chats
// @Produce json
// @Success 200 {array} models.ChatWithLastMessage
// @Router /api/v1/chats [get]
func (h *ChatHandler) GetChats(c *gin.Context) {
	userID, _ := c.Get("userID")
	chats, err := h.chatService.GetUserChats(c.Request.Context(), userID.(uint))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, chats)
}

// GetChat godoc
// @Summary Получить чат по ID
// @Tags chats
// @Param id path int true "Chat ID"
// @Produce json
// @Success 200 {object} models.ChatWithLastMessage
// @Router /api/v1/chats/:id [get]
func (h *ChatHandler) GetChat(c *gin.Context) {
	chatID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid chat id"})
		return
	}

	userID, _ := c.Get("userID")
	chat, err := h.chatService.GetChat(c.Request.Context(), uint(chatID), userID.(uint))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, chat)
}

// CreateChat godoc
// @Summary Создать новый чат
// @Tags chats
// @Accept json
// @Produce json
// @Param input body models.CreateChatInput true "Данные чата"
// @Success 200 {object} models.Chat
// @Router /api/v1/chats [post]
func (h *ChatHandler) CreateChat(c *gin.Context) {
	var input models.CreateChatInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID, _ := c.Get("userID")
	chat, err := h.chatService.CreateChat(c.Request.Context(), userID.(uint), input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, chat)
}

// GetOrCreatePrivateChat godoc
// @Summary Получить или создать приватный чат
// @Tags chats
// @Param user_id path int true "User ID"
// @Produce json
// @Success 200 {object} models.Chat
// @Router /api/v1/chats/private/:user_id [post]
func (h *ChatHandler) GetOrCreatePrivateChat(c *gin.Context) {
	userID2, err := strconv.ParseUint(c.Param("user_id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user id"})
		return
	}

	userID1, _ := c.Get("userID")
	chat, err := h.chatService.GetOrCreatePrivateChat(c.Request.Context(), userID1.(uint), uint(userID2))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, chat)
}

// GetMembers godoc
// @Summary Получить участников чата
// @Tags chats
// @Param id path int true "Chat ID"
// @Produce json
// @Success 200 {array} models.ChatMember
// @Router /api/v1/chats/:id/members [get]
func (h *ChatHandler) GetMembers(c *gin.Context) {
	chatID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid chat id"})
		return
	}

	members, err := h.chatService.GetMembers(c.Request.Context(), uint(chatID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, members)
}

// GetMessages godoc
// @Summary Получить сообщения чата
// @Tags messages
// @Param id path int true "Chat ID"
// @Param limit query int false "Limit" default(50)
// @Param offset query int false "Offset" default(0)
// @Produce json
// @Success 200 {array} models.Message
// @Router /api/v1/chats/:id/messages [get]
func (h *ChatHandler) GetMessages(c *gin.Context) {
	chatID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid chat id"})
		return
	}

	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	userID, _ := c.Get("userID")
	messages, err := h.messageService.GetMessages(c.Request.Context(), int(chatID), int(userID.(uint)), limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, messages)
}
