package services

import (
	"context"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"
	"telegram-clone/internal/models"
	"telegram-clone/internal/repository"
	"telegram-clone/internal/websocket"
)

var (
	ErrChatNotFound      = errors.New("chat not found")
	ErrChatAlreadyExists = errors.New("chat already exists")
	ErrNotMember         = errors.New("user is not a member of this chat")
	ErrCannotCreateEmpty = errors.New("cannot create chat without members")
)

// ChatService сервис для работы с чатами
type ChatService struct {
	chatRepo       repository.ChatRepository
	memberRepo     repository.ChatMemberRepository
	userRepo       repository.UserRepository
	messageRepo    repository.MessageRepository
	wsHub          *websocket.Hub
}

func NewChatService(
	chatRepo repository.ChatRepository,
	memberRepo repository.ChatMemberRepository,
	userRepo repository.UserRepository,
	messageRepo repository.MessageRepository,
	wsHub *websocket.Hub,
) *ChatService {
	return &ChatService{
		chatRepo:    chatRepo,
		memberRepo:  memberRepo,
		userRepo:    userRepo,
		messageRepo: messageRepo,
		wsHub:       wsHub,
	}
}

// CreateChat создаёт новый чат
func (s *ChatService) CreateChat(ctx context.Context, createdBy uint, input models.CreateChatInput) (*models.Chat, error) {
	if len(input.UserIDs) == 0 {
		return nil, ErrCannotCreateEmpty
	}

	// Для приватного чата проверяем, не существует ли уже
	if input.Type == models.ChatTypePrivate && len(input.UserIDs) == 1 {
		existingChat, err := s.chatRepo.GetPrivateChat(ctx, createdBy, input.UserIDs[0])
		if err == nil && existingChat != nil && existingChat.ID > 0 {
			return existingChat, nil
		}
	}

	chat := &models.Chat{
		Type:      input.Type,
		Name:      input.Name,
		CreatedBy: createdBy,
	}

	if err := s.chatRepo.Create(ctx, chat); err != nil {
		return nil, err
	}

	// Добавляем создателя как владельца
	ownerMember := &models.ChatMember{
		ChatID:   chat.ID,
		UserID:   createdBy,
		Role:     "owner",
		JoinedAt: time.Now(),
	}
	if err := s.memberRepo.AddMember(ctx, ownerMember); err != nil {
		return nil, err
	}

	// Добавляем остальных участников
	for _, userID := range input.UserIDs {
		if userID == createdBy {
			continue
		}
		member := &models.ChatMember{
			ChatID:   chat.ID,
			UserID:   userID,
			Role:     "member",
			JoinedAt: time.Now(),
		}
		if err := s.memberRepo.AddMember(ctx, member); err != nil {
			return nil, err
		}

		// Уведомляем пользователя о добавлении в чат
		s.notifyUserAboutNewChat(userID, chat.ID)
	}

	return chat, nil
}

// GetChat возвращает чат по ID
func (s *ChatService) GetChat(ctx context.Context, chatID, userID uint) (*models.ChatWithLastMessage, error) {
	// Проверяем, является ли пользователь участником
	isMember, err := s.memberRepo.IsMember(ctx, chatID, userID)
	if err != nil || !isMember {
		return nil, ErrNotMember
	}

	chat, err := s.chatRepo.GetByID(ctx, chatID)
	if err != nil {
		return nil, ErrChatNotFound
	}

	memberCount, _ := s.chatRepo.GetMemberCount(ctx, chatID)
	unreadCount, _ := s.messageRepo.GetUnreadCount(ctx, chatID, userID)

	lastMessage, _ := s.messageRepo.GetLastMessage(ctx, chatID)

	return &models.ChatWithLastMessage{
		Chat:        *chat,
		LastMessage: lastMessage,
		MemberCount: memberCount,
		UnreadCount: unreadCount,
	}, nil
}

// GetUserChats возвращает все чаты пользователя
func (s *ChatService) GetUserChats(ctx context.Context, userID uint) ([]*models.ChatWithLastMessage, error) {
	return s.chatRepo.GetUserChats(ctx, userID)
}

// GetOrCreatePrivateChat возвращает или создаёт приватный чат между двумя пользователями
func (s *ChatService) GetOrCreatePrivateChat(ctx context.Context, userID1, userID2 uint) (*models.Chat, error) {
	// Проверяем существующий чат
	existingChat, err := s.chatRepo.GetPrivateChat(ctx, userID1, userID2)
	
	// Если чат найден (ID > 0), возвращаем его
	if err == nil && existingChat != nil && existingChat.ID > 0 {
		return existingChat, nil
	}

	// Если ошибка не "не найдено", возвращаем её
	if err != nil && err != gorm.ErrRecordNotFound {
		return nil, err
	}

	// Создаём новый чат
	input := models.CreateChatInput{
		Type:    models.ChatTypePrivate,
		UserIDs: []uint{userID2},
	}

	chat, err := s.CreateChat(ctx, userID1, input)
	if err != nil {
		return nil, err
	}

	return chat, nil
}

// AddMember добавляет участника в чат
func (s *ChatService) AddMember(ctx context.Context, chatID, userID, targetUserID uint) error {
	// Проверяем права добавляющего
	member, err := s.memberRepo.GetMember(ctx, chatID, userID)
	if err != nil || (member.Role != "owner" && member.Role != "admin") {
		return errors.New("insufficient permissions")
	}

	member = &models.ChatMember{
		ChatID:   chatID,
		UserID:   targetUserID,
		Role:     "member",
		JoinedAt: time.Now(),
	}

	return s.memberRepo.AddMember(ctx, member)
}

// RemoveMember удаляет участника из чата
func (s *ChatService) RemoveMember(ctx context.Context, chatID, userID, targetUserID uint) error {
	// Проверяем права
	member, err := s.memberRepo.GetMember(ctx, chatID, userID)
	if err != nil || (member.Role != "owner" && member.Role != "admin") {
		return errors.New("insufficient permissions")
	}

	return s.memberRepo.RemoveMember(ctx, chatID, targetUserID)
}

// GetMembers возвращает всех участников чата
func (s *ChatService) GetMembers(ctx context.Context, chatID uint) ([]*models.ChatMember, error) {
	return s.memberRepo.GetMembers(ctx, chatID)
}

func (s *ChatService) notifyUserAboutNewChat(userID, chatID uint) {
	// Отправляем уведомление через WebSocket
	s.wsHub.SendToUser(userID, []byte(`{"type":"new_chat","payload":{"chat_id":`+fmt.Sprint(chatID)+`}}`))
}
