package repository

import (
	"context"

	"gorm.io/gorm"
	"telegram-clone/internal/models"
)

type chatMemberRepository struct {
	db *gorm.DB
}

func NewChatMemberRepository(db *gorm.DB) ChatMemberRepository {
	return &chatMemberRepository{db: db}
}

func (r *chatMemberRepository) AddMember(ctx context.Context, member *models.ChatMember) error {
	return r.db.WithContext(ctx).Create(member).Error
}

func (r *chatMemberRepository) RemoveMember(ctx context.Context, chatID, userID uint) error {
	return r.db.WithContext(ctx).Where("chat_id = ? AND user_id = ?", chatID, userID).Delete(&models.ChatMember{}).Error
}

func (r *chatMemberRepository) GetMember(ctx context.Context, chatID, userID uint) (*models.ChatMember, error) {
	var member models.ChatMember
	err := r.db.WithContext(ctx).
		Preload("User").
		Where("chat_id = ? AND user_id = ?", chatID, userID).
		First(&member).Error
	if err != nil {
		return nil, err
	}
	return &member, nil
}

func (r *chatMemberRepository) GetMembers(ctx context.Context, chatID uint) ([]*models.ChatMember, error) {
	var members []*models.ChatMember
	err := r.db.WithContext(ctx).
		Preload("User").
		Where("chat_id = ?", chatID).
		Find(&members).Error
	return members, err
}

func (r *chatMemberRepository) IsMember(ctx context.Context, chatID, userID uint) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&models.ChatMember{}).
		Where("chat_id = ? AND user_id = ?", chatID, userID).
		Count(&count).Error
	return count > 0, err
}
