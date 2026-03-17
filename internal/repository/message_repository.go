package repository

import (
	"context"
	"time"

	"gorm.io/gorm"
	"telegram-clone/internal/models"
)

type messageRepository struct {
	db *gorm.DB
}

func NewMessageRepository(db *gorm.DB) MessageRepository {
	return &messageRepository{db: db}
}

func (r *messageRepository) Create(ctx context.Context, message *models.Message) error {
	return r.db.WithContext(ctx).Create(message).Error
}

func (r *messageRepository) GetByID(ctx context.Context, id uint) (*models.Message, error) {
	var message models.Message
	err := r.db.WithContext(ctx).
		Preload("Sender").
		Preload("ReplyTo.Sender").
		First(&message, id).Error
	if err != nil {
		return nil, err
	}
	return &message, nil
}

func (r *messageRepository) GetChatMessages(ctx context.Context, chatID uint, limit, offset int) ([]*models.Message, error) {
	var messages []*models.Message
	err := r.db.WithContext(ctx).
		Where("chat_id = ? AND is_deleted = ?", chatID, false).
		Preload("Sender").
		Preload("ReplyTo.Sender").
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&messages).Error
	return messages, err
}

func (r *messageRepository) Update(ctx context.Context, message *models.Message) error {
	return r.db.WithContext(ctx).Save(message).Error
}

func (r *messageRepository) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Model(&models.Message{}).Where("id = ?", id).Update("is_deleted", true).Error
}

func (r *messageRepository) GetLastMessage(ctx context.Context, chatID uint) (*models.Message, error) {
	var message models.Message
	err := r.db.WithContext(ctx).
		Where("chat_id = ? AND is_deleted = ?", chatID, false).
		Order("created_at DESC").
		First(&message).Error
	if err != nil {
		return nil, err
	}
	return &message, nil
}

func (r *messageRepository) MarkAsDelivered(ctx context.Context, messageID, userID uint) error {
	now := time.Now()
	return r.db.WithContext(ctx).Model(&models.MessageStatus{}).
		Where("message_id = ? AND user_id = ?", messageID, userID).
		Updates(map[string]interface{}{
			"is_delivered": true,
			"delivered_at": now,
		}).Error
}

func (r *messageRepository) MarkAsRead(ctx context.Context, messageID, userID uint) error {
	now := time.Now()
	return r.db.WithContext(ctx).Model(&models.MessageStatus{}).
		Where("message_id = ? AND user_id = ?", messageID, userID).
		Updates(map[string]interface{}{
			"is_read": true,
			"read_at": now,
		}).Error
}

func (r *messageRepository) MarkChatAsRead(ctx context.Context, chatID, userID uint) error {
	now := time.Now()
	return r.db.WithContext(ctx).Exec(`
		UPDATE message_statuses ms
		SET is_read = true, read_at = ?
		WHERE ms.user_id = ? AND ms.is_read = false
		AND EXISTS (SELECT 1 FROM messages m WHERE m.id = ms.message_id AND m.chat_id = ?)
	`, now, userID, chatID).Error
}

func (r *messageRepository) GetUnreadCount(ctx context.Context, chatID, userID uint) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&models.MessageStatus{}).
		Joins("JOIN messages m ON m.id = message_statuses.message_id").
		Where("m.chat_id = ? AND message_statuses.user_id = ? AND message_statuses.is_read = false", chatID, userID).
		Count(&count).Error
	return count, err
}
