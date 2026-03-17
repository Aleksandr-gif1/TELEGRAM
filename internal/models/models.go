package models

import (
	"time"

	"gorm.io/gorm"
)

// User представляет пользователя
type User struct {
	ID           uint           `gorm:"primaryKey" json:"id"`
	Username     string         `gorm:"uniqueIndex;size:50" json:"username"`
	Email        string         `gorm:"uniqueIndex;size:100" json:"email"`
	PasswordHash string         `gorm:"size:255" json:"-"`
	FirstName    string         `gorm:"size:50" json:"first_name"`
	LastName     string         `gorm:"size:50" json:"last_name"`
	Phone        string         `gorm:"size:20" json:"phone"`
	Avatar       string         `gorm:"size:255" json:"avatar"`
	Bio          string         `gorm:"type:text" json:"bio"`
	IsOnline     bool           `gorm:"default:false" json:"is_online"`
	LastSeen     *time.Time     `json:"last_seen"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}

// ChatType тип чата
type ChatType string

const (
	ChatTypePrivate ChatType = "private"
	ChatTypeGroup   ChatType = "group"
	ChatTypeChannel ChatType = "channel"
)

// Chat представляет чат (личный или групповой)
type Chat struct {
	ID        uint           `gorm:"primaryKey;autoIncrement" json:"id"`
	Type      ChatType       `gorm:"size:20" json:"type"` // private, group, channel
	Name      string         `gorm:"size:100" json:"name"`
	Avatar    string         `gorm:"size:255" json:"avatar"`
	CreatedBy uint           `json:"created_by"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
	Members   []ChatMember   `gorm:"foreignKey:ChatID" json:"members,omitempty"`
}

// ChatMember представляет участника чата
type ChatMember struct {
	ID       uint      `gorm:"primaryKey" json:"-"`
	ChatID   uint      `gorm:"uniqueIndex:idx_chat_user" json:"chat_id"`
	UserID   uint      `gorm:"uniqueIndex:idx_chat_user" json:"user_id"`
	Role     string    `gorm:"size:20" json:"role"` // owner, admin, member
	JoinedAt time.Time `json:"joined_at"`
	User     User      `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Chat     Chat      `gorm:"foreignKey:ChatID" json:"chat,omitempty"`
}

// MessageType тип сообщения
type MessageType string

const (
	MessageTypeText  MessageType = "text"
	MessageTypeImage MessageType = "image"
	MessageTypeVideo MessageType = "video"
	MessageTypeFile  MessageType = "file"
	MessageTypeAudio MessageType = "audio"
)

// Message представляет сообщение
type Message struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	ChatID    uint           `gorm:"index" json:"chat_id"`
	SenderID  uint           `json:"sender_id"`
	Content   string         `gorm:"type:text" json:"content"`
	Type      MessageType    `gorm:"size:20" json:"type"`
	MediaURL  string         `gorm:"size:255" json:"media_url,omitempty"`
	FileName  string         `gorm:"size:255" json:"file_name,omitempty"`
	FileSize  int64          `json:"file_size,omitempty"`
	ReplyToID *uint          `json:"reply_to_id,omitempty"`
	IsEdited  bool           `gorm:"default:false" json:"is_edited"`
	IsDeleted bool           `gorm:"default:false" json:"is_deleted"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	Sender    User           `gorm:"foreignKey:SenderID" json:"sender,omitempty"`
	Chat      Chat           `gorm:"foreignKey:ChatID" json:"chat,omitempty"`
	ReplyTo   *Message       `gorm:"foreignKey:ReplyToID" json:"reply_to,omitempty"`
}

// MessageStatus статус доставки сообщения
type MessageStatus struct {
	ID          uint       `gorm:"primaryKey" json:"-"`
	MessageID   uint       `gorm:"uniqueIndex:idx_msg_user" json:"message_id"`
	UserID      uint       `gorm:"uniqueIndex:idx_msg_user" json:"user_id"`
	IsRead      bool       `gorm:"default:false" json:"is_read"`
	IsDelivered bool       `gorm:"default:false" json:"is_delivered"`
	ReadAt      *time.Time `json:"read_at,omitempty"`
	DeliveredAt *time.Time `json:"delivered_at,omitempty"`
}

// Contact представляет контакт пользователя
type Contact struct {
	ID        uint      `gorm:"primaryKey" json:"-"`
	UserID    uint      `json:"user_id"`
	ContactID uint      `json:"contact_id"`
	FirstName string    `gorm:"size:50" json:"first_name"`
	LastName  string    `gorm:"size:50" json:"last_name"`
	Phone     string    `gorm:"size:20" json:"phone"`
	CreatedAt time.Time `json:"created_at"`
	User      User      `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Contact   User      `gorm:"foreignKey:ContactID" json:"contact,omitempty"`
}

// ChatWithLastMessage чат с последним сообщением
type ChatWithLastMessage struct {
	Chat
	LastMessage   *Message `json:"last_message,omitempty"`
	UnreadCount   int64    `json:"unread_count"`
	MemberCount   int64    `json:"member_count"`
	IsMuted       bool     `json:"is_muted"`
}

// CreateChatInput данные для создания чата
type CreateChatInput struct {
	Type    ChatType `json:"type"`
	Name    string   `json:"name"`
	UserIDs []uint   `json:"user_ids"`
}

// SendMessageInput данные для отправки сообщения
type SendMessageInput struct {
	ChatID    uint        `json:"chat_id"`
	SenderID  uint        `json:"sender_id"`
	Content   string      `json:"content"`
	Type      MessageType `json:"type"`
	ReplyToID *uint       `json:"reply_to_id"`
}

// UpdateMessageInput данные для обновления сообщения
type UpdateMessageInput struct {
	Content string `json:"content"`
}
