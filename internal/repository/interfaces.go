package repository

import (
	"context"

	"telegram-clone/internal/models"
)

// UserRepository интерфейс для работы с пользователями
type UserRepository interface {
	Create(ctx context.Context, user *models.User) error
	GetByID(ctx context.Context, id uint) (*models.User, error)
	GetByUsername(ctx context.Context, username string) (*models.User, error)
	GetByEmail(ctx context.Context, email string) (*models.User, error)
	Update(ctx context.Context, user *models.User) error
	Delete(ctx context.Context, id uint) error
	SetOnline(ctx context.Context, id uint, isOnline bool) error
	Search(ctx context.Context, query string, limit int) ([]*models.User, error)
	GetByIDs(ctx context.Context, ids []uint) ([]*models.User, error)
}

// ChatRepository интерфейс для работы с чатами
type ChatRepository interface {
	Create(ctx context.Context, chat *models.Chat) error
	GetByID(ctx context.Context, id uint) (*models.Chat, error)
	GetUserChats(ctx context.Context, userID uint) ([]*models.ChatWithLastMessage, error)
	GetPrivateChat(ctx context.Context, userID1, userID2 uint) (*models.Chat, error)
	Update(ctx context.Context, chat *models.Chat) error
	Delete(ctx context.Context, id uint) error
	GetMemberCount(ctx context.Context, chatID uint) (int64, error)
}

// ChatMemberRepository интерфейс для работы с участниками чатов
type ChatMemberRepository interface {
	AddMember(ctx context.Context, member *models.ChatMember) error
	RemoveMember(ctx context.Context, chatID, userID uint) error
	GetMember(ctx context.Context, chatID, userID uint) (*models.ChatMember, error)
	GetMembers(ctx context.Context, chatID uint) ([]*models.ChatMember, error)
	IsMember(ctx context.Context, chatID, userID uint) (bool, error)
}

// MessageRepository интерфейс для работы с сообщениями
type MessageRepository interface {
	Create(ctx context.Context, message *models.Message) error
	GetByID(ctx context.Context, id uint) (*models.Message, error)
	GetChatMessages(ctx context.Context, chatID uint, limit, offset int) ([]*models.Message, error)
	Update(ctx context.Context, message *models.Message) error
	Delete(ctx context.Context, id uint) error
	GetLastMessage(ctx context.Context, chatID uint) (*models.Message, error)
	MarkAsDelivered(ctx context.Context, messageID, userID uint) error
	MarkAsRead(ctx context.Context, messageID, userID uint) error
	MarkChatAsRead(ctx context.Context, chatID, userID uint) error
	GetUnreadCount(ctx context.Context, chatID, userID uint) (int64, error)
}

// ContactRepository интерфейс для работы с контактами
type ContactRepository interface {
	Add(ctx context.Context, contact *models.Contact) error
	Remove(ctx context.Context, userID, contactID uint) error
	GetContacts(ctx context.Context, userID uint) ([]*models.Contact, error)
}
