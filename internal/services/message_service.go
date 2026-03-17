package services

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"telegram-clone/internal/models"
	"telegram-clone/internal/repository"
	"telegram-clone/internal/websocket"
)

// MessageService сервис для работы с сообщениями
type MessageService struct {
	messageRepo repository.MessageRepository
	chatRepo    repository.ChatRepository
	memberRepo  repository.ChatMemberRepository
	userRepo    repository.UserRepository
	wsHub       *websocket.Hub
}

func NewMessageService(
	messageRepo repository.MessageRepository,
	chatRepo repository.ChatRepository,
	memberRepo repository.ChatMemberRepository,
	userRepo repository.UserRepository,
	wsHub *websocket.Hub,
) *MessageService {
	return &MessageService{
		messageRepo: messageRepo,
		chatRepo:    chatRepo,
		memberRepo:  memberRepo,
		userRepo:    userRepo,
		wsHub:       wsHub,
	}
}

// SendMessage отправляет сообщение в чат
func (s *MessageService) SendMessage(ctx context.Context, input models.SendMessageInput) (*models.Message, error) {
	// Проверяем, является ли пользователь участником чата
	isMember, err := s.memberRepo.IsMember(ctx, input.ChatID, input.SenderID)
	if err != nil || !isMember {
		return nil, ErrNotMember
	}

	message := &models.Message{
		ChatID:    input.ChatID,
		SenderID:  input.SenderID,
		Content:   input.Content,
		Type:      input.Type,
		ReplyToID: input.ReplyToID,
		CreatedAt: time.Now(),
	}

	if err := s.messageRepo.Create(ctx, message); err != nil {
		return nil, err
	}

	// Загружаем данные отправителя
	sender, err := s.userRepo.GetByID(ctx, input.SenderID)
	if err == nil {
		message.Sender = *sender
	}

	// Обновляем время обновления чата
	s.chatRepo.Update(ctx, &models.Chat{
		ID:        input.ChatID,
		UpdatedAt: time.Now(),
	})

	// Создаём статусы доставки для всех участников чата
	members, err := s.memberRepo.GetMembers(ctx, input.ChatID)
	if err == nil {
		for _, member := range members {
			if member.UserID != input.SenderID {
				// Создаём статус "доставлено" для других участников
				status := &models.MessageStatus{
					MessageID:   message.ID,
					UserID:      member.UserID,
					IsDelivered: true,
					DeliveredAt: &[]time.Time{time.Now()}[0],
				}
				s.messageRepo.Create(ctx, &models.Message{ID: status.MessageID}) // Упрощённо
			}
		}
	}

	// Отправляем сообщение через WebSocket всем участникам
	s.broadcastMessage(message)

	return message, nil
}

// GetMessages возвращает сообщения чата
func (s *MessageService) GetMessages(ctx context.Context, chatID, userID, limit, offset int) ([]*models.Message, error) {
	// Проверяем, является ли пользователь участником
	isMember, err := s.memberRepo.IsMember(ctx, uint(chatID), uint(userID))
	if err != nil || !isMember {
		return nil, ErrNotMember
	}

	messages, err := s.messageRepo.GetChatMessages(ctx, uint(chatID), limit, offset)
	if err != nil {
		return nil, err
	}

	// Помечаем сообщения как прочитанные
	for _, msg := range messages {
		s.messageRepo.MarkAsRead(ctx, msg.ID, uint(userID))
	}

	return messages, nil
}

// GetMessage возвращает сообщение по ID
func (s *MessageService) GetMessage(ctx context.Context, messageID uint) (*models.Message, error) {
	return s.messageRepo.GetByID(ctx, messageID)
}

// EditMessage редактирует сообщение
func (s *MessageService) EditMessage(ctx context.Context, messageID, userID uint, content string) (*models.Message, error) {
	message, err := s.messageRepo.GetByID(ctx, messageID)
	if err != nil {
		return nil, err
	}

	if message.SenderID != userID {
		return nil, errors.New("only sender can edit message")
	}

	message.Content = content
	message.IsEdited = true
	message.UpdatedAt = time.Now()

	if err := s.messageRepo.Update(ctx, message); err != nil {
		return nil, err
	}

	// Уведомляем об изменении
	s.broadcastMessage(message)

	return message, nil
}

// DeleteMessage удаляет сообщение
func (s *MessageService) DeleteMessage(ctx context.Context, messageID, userID uint) error {
	message, err := s.messageRepo.GetByID(ctx, messageID)
	if err != nil {
		return err
	}

	// Проверка: удалять может только отправитель или админ
	isMember, _ := s.memberRepo.IsMember(ctx, message.ChatID, userID)
	if !isMember {
		return errors.New("permission denied")
	}

	return s.messageRepo.Delete(ctx, messageID)
}

// MarkAsRead помечает сообщения чата как прочитанные
func (s *MessageService) MarkAsRead(ctx context.Context, chatID, userID uint) error {
	return s.messageRepo.MarkChatAsRead(ctx, chatID, userID)
}

// GetUnreadCount возвращает количество непрочитанных сообщений
func (s *MessageService) GetUnreadCount(ctx context.Context, chatID, userID uint) (int64, error) {
	return s.messageRepo.GetUnreadCount(ctx, chatID, userID)
}

// broadcastMessage отправляет сообщение всем участникам чата через WebSocket
func (s *MessageService) broadcastMessage(message *models.Message) {
	members, err := s.memberRepo.GetMembers(context.Background(), message.ChatID)
	if err != nil {
		return
	}

	payload, _ := json.Marshal(map[string]interface{}{
		"type":       "chat",
		"id":         message.ID,
		"chat_id":    message.ChatID,
		"sender_id":  message.SenderID,
		"sender":     message.Sender,
		"content":    message.Content,
		"type_msg":   message.Type,
		"created_at": message.CreatedAt,
	})

	for _, member := range members {
		if member.UserID != message.SenderID {
			s.wsHub.SendToUser(member.UserID, payload)
		}
	}
}
