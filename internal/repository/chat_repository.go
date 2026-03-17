package repository

import (
	"context"

	"gorm.io/gorm"
	"telegram-clone/internal/models"
)

type chatRepository struct {
	db *gorm.DB
}

func NewChatRepository(db *gorm.DB) ChatRepository {
	return &chatRepository{db: db}
}

func (r *chatRepository) Create(ctx context.Context, chat *models.Chat) error {
	return r.db.WithContext(ctx).Create(chat).Error
}

func (r *chatRepository) GetByID(ctx context.Context, id uint) (*models.Chat, error) {
	var chat models.Chat
	err := r.db.WithContext(ctx).
		Preload("Members.User").
		First(&chat, id).Error
	if err != nil {
		return nil, err
	}
	return &chat, nil
}

func (r *chatRepository) GetUserChats(ctx context.Context, userID uint) ([]*models.ChatWithLastMessage, error) {
	var chats []*models.ChatWithLastMessage

	// Получаем чаты, где пользователь является участником
	query := `
		SELECT 
			c.id, c.type, c.name, c.avatar, c.created_by, c.created_at, c.updated_at,
			(SELECT COUNT(*) FROM chat_members WHERE chat_id = c.id) as member_count,
			(SELECT COUNT(*) FROM messages m2 
			 JOIN message_statuses ms ON m2.id = ms.message_id 
			 WHERE m2.chat_id = c.id AND ms.user_id = ? AND ms.is_read = false) as unread_count
		FROM chats c
		INNER JOIN chat_members cm ON c.id = cm.chat_id
		WHERE cm.user_id = ? AND c.deleted_at IS NULL
		ORDER BY c.updated_at DESC
	`

	rows, err := r.db.WithContext(ctx).Raw(query, userID, userID).Rows()
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		chat := &models.ChatWithLastMessage{}
		err := r.db.WithContext(ctx).ScanRows(rows, chat)
		if err != nil {
			return nil, err
		}
		chats = append(chats, chat)
	}

	// Загружаем последние сообщения
	for _, chat := range chats {
		var msg models.Message
		if err := r.db.WithContext(ctx).
			Where("chat_id = ?", chat.ID).
			Order("created_at DESC").
			First(&msg).Error; err == nil {
			chat.LastMessage = &msg
		}
	}

	return chats, nil
}

func (r *chatRepository) GetPrivateChat(ctx context.Context, userID1, userID2 uint) (*models.Chat, error) {
	var chat models.Chat

	// Ищем чат где оба пользователя являются участниками
	query := `
		SELECT c.* FROM chats c
		INNER JOIN chat_members cm1 ON c.id = cm1.chat_id AND cm1.user_id = ?
		INNER JOIN chat_members cm2 ON c.id = cm2.chat_id AND cm2.user_id = ?
		WHERE c.type = 'private' AND c.deleted_at IS NULL
		LIMIT 1
	`

	err := r.db.WithContext(ctx).Raw(query, userID1, userID2).Scan(&chat).Error
	if err != nil {
		return nil, err
	}

	// Если ничего не найдено, возвращаем ошибку
	if chat.ID == 0 {
		return nil, gorm.ErrRecordNotFound
	}

	return &chat, nil
}

func (r *chatRepository) Update(ctx context.Context, chat *models.Chat) error {
	return r.db.WithContext(ctx).Save(chat).Error
}

func (r *chatRepository) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&models.Chat{}, id).Error
}

func (r *chatRepository) GetMemberCount(ctx context.Context, chatID uint) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&models.ChatMember{}).Where("chat_id = ?", chatID).Count(&count).Error
	return count, err
}
