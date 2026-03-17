package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"telegram-clone/internal/models"
	"telegram-clone/internal/services"
)

// MessageHandler обработчики для сообщений
type MessageHandler struct {
	messageService *services.MessageService
}

func NewMessageHandler(messageService *services.MessageService) *MessageHandler {
	return &MessageHandler{messageService: messageService}
}

// SendMessage godoc
// @Summary Отправить сообщение
// @Tags messages
// @Accept json
// @Produce json
// @Param input body models.SendMessageInput true "Данные сообщения"
// @Success 200 {object} models.Message
// @Router /api/v1/messages [post]
func (h *MessageHandler) SendMessage(c *gin.Context) {
	var input models.SendMessageInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID, _ := c.Get("userID")
	input.SenderID = userID.(uint)

	message, err := h.messageService.SendMessage(c.Request.Context(), input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, message)
}

// GetMessage godoc
// @Summary Получить сообщение по ID
// @Tags messages
// @Param id path int true "Message ID"
// @Produce json
// @Success 200 {object} models.Message
// @Router /api/v1/messages/:id [get]
func (h *MessageHandler) GetMessage(c *gin.Context) {
	messageID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid message id"})
		return
	}

	message, err := h.messageService.GetMessage(c.Request.Context(), uint(messageID))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, message)
}

// EditMessage godoc
// @Summary Редактировать сообщение
// @Tags messages
// @Param id path int true "Message ID"
// @Accept json
// @Produce json
// @Param input body models.UpdateMessageInput true "Новый контент"
// @Success 200 {object} models.Message
// @Router /api/v1/messages/:id [put]
func (h *MessageHandler) EditMessage(c *gin.Context) {
	messageID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid message id"})
		return
	}

	var input models.UpdateMessageInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID, _ := c.Get("userID")
	message, err := h.messageService.EditMessage(c.Request.Context(), uint(messageID), userID.(uint), input.Content)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, message)
}

// DeleteMessage godoc
// @Summary Удалить сообщение
// @Tags messages
// @Param id path int true "Message ID"
// @Produce json
// @Success 200 {object} map[string]string
// @Router /api/v1/messages/:id [delete]
func (h *MessageHandler) DeleteMessage(c *gin.Context) {
	messageID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid message id"})
		return
	}

	userID, _ := c.Get("userID")
	if err := h.messageService.DeleteMessage(c.Request.Context(), uint(messageID), userID.(uint)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}

// MarkAsRead godoc
// @Summary Пометить сообщения чата как прочитанные
// @Tags messages
// @Param id path int true "Chat ID"
// @Produce json
// @Success 200 {object} map[string]string
// @Router /api/v1/chats/:id/read [post]
func (h *MessageHandler) MarkAsRead(c *gin.Context) {
	chatID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid chat id"})
		return
	}

	userID, _ := c.Get("userID")
	if err := h.messageService.MarkAsRead(c.Request.Context(), uint(chatID), userID.(uint)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "marked as read"})
}

// GetUnreadCount godoc
// @Summary Получить количество непрочитанных сообщений
// @Tags messages
// @Param id path int true "Chat ID"
// @Produce json
// @Success 200 {object} map[string]int64
// @Router /api/v1/chats/:id/unread [get]
func (h *MessageHandler) GetUnreadCount(c *gin.Context) {
	chatID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid chat id"})
		return
	}

	userID, _ := c.Get("userID")
	count, err := h.messageService.GetUnreadCount(c.Request.Context(), uint(chatID), userID.(uint))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"unread_count": count})
}
