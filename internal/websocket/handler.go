package websocket

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

const (
	writeWait      = 10 * time.Second
	pongWait       = 60 * time.Second
	pingPeriod     = (pongWait * 9) / 10
	maxMessageSize = 512 * 1024
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

// MessageType тип сообщения
type MessageType string

const (
	MessageTypeChat    MessageType = "chat"
	MessageTypeStatus  MessageType = "status"
	MessageTypeTyping  MessageType = "typing"
	MessageTypeOnline  MessageType = "online"
	MessageTypeOffline MessageType = "offline"
)

// WSMessage структура WebSocket сообщения
type WSMessage struct {
	Type      MessageType     `json:"type"`
	Payload   json.RawMessage `json:"payload"`
	Timestamp time.Time       `json:"timestamp"`
}

// ChatMessagePayload полезная нагрузка для сообщения чата
type ChatMessagePayload struct {
	ChatID  uint   `json:"chat_id"`
	SenderID uint  `json:"sender_id"`
	Content string `json:"content"`
}

// StatusPayload полезная нагрузка для статуса
type StatusPayload struct {
	UserID   uint `json:"user_id"`
	IsOnline bool `json:"is_online"`
}

// TypingPayload полезная нагрузка для статуса набора текста
type TypingPayload struct {
	ChatID uint `json:"chat_id"`
	UserID uint `json:"user_id"`
}

// WSHandler обработчик WebSocket соединений
type WSHandler struct {
	hub *Hub
}

func NewWSHandler(hub *Hub) *WSHandler {
	return &WSHandler{hub: hub}
}

// HandleWS обрабатывает WebSocket соединение
func (h *WSHandler) HandleWS(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(401, gin.H{"error": "unauthorized"})
		return
	}

	userIDUint, ok := userID.(uint)
	if !ok {
		c.JSON(401, gin.H{"error": "invalid user id"})
		return
	}

	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		return
	}

	client := &Client{
		ID:     c.ClientIP(),
		UserID: userIDUint,
		Conn:   conn,
		Send:   make(chan []byte, 256),
	}

	h.hub.register <- client

	go h.writePump(client)
	go h.readPump(client)
}

func (h *WSHandler) readPump(client *Client) {
	defer func() {
		h.hub.unregister <- client
		client.Conn.Close()
	}()

	client.Conn.SetReadLimit(maxMessageSize)
	client.Conn.SetReadDeadline(time.Now().Add(pongWait))
	client.Conn.SetPongHandler(func(string) error {
		client.Conn.SetReadDeadline(time.Now().Add(pongWait))
		return nil
	})

	for {
		_, message, err := client.Conn.ReadMessage()
		if err != nil {
			break
		}

		// Обработка входящего сообщения
		var wsMsg WSMessage
		if err := json.Unmarshal(message, &wsMsg); err != nil {
			continue
		}

		// Здесь можно добавить обработку различных типов сообщений
		switch wsMsg.Type {
		case MessageTypeTyping:
			// Обработка статуса набора текста
			h.handleTyping(wsMsg.Payload)
		}
	}
}

func (h *WSHandler) writePump(client *Client) {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		client.Conn.Close()
	}()

	for {
		select {
		case message, ok := <-client.Send:
			client.Conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				client.Conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			w, err := client.Conn.NextWriter(websocket.TextMessage)
			if err != nil {
				return
			}
			w.Write(message)

			if err := w.Close(); err != nil {
				return
			}

		case <-ticker.C:
			client.Conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := client.Conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

func (h *WSHandler) handleTyping(payload json.RawMessage) {
	// Обработка статуса набора текста
	var typing TypingPayload
	if err := json.Unmarshal(payload, &typing); err != nil {
		return
	}
	// Отправить статус другим участникам чата
}
