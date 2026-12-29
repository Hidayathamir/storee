package repository

import (
	"context"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/entity"
	"gorm.io/gorm"
)

//go:generate moq -out=../../mock/MockRepositoryChat.go -pkg=mock . ChatRepository

type ChatRepository interface {
	Create(ctx context.Context, db *gorm.DB, chat *entity.Chat) error
	FindByClientMessageID(ctx context.Context, db *gorm.DB, chat *entity.Chat, senderID int64, clientMessageID string) (bool, error)
	FindByIDOfUser(ctx context.Context, db *gorm.DB, chat *entity.Chat, id int64, userID int64) error
	CanWrite(ctx context.Context, db *gorm.DB, senderID int64, recipientID int64) (bool, error)
	FindThread(ctx context.Context, db *gorm.DB, chatList *entity.ChatList, userID int64, peerID int64, beforeID int64, limit int) error
	ListConversations(ctx context.Context, db *gorm.DB, conversationList *entity.ConversationList, userID int64, beforeID int64, limit int) error
	MarkThreadRead(ctx context.Context, db *gorm.DB, userID int64, peerID int64, upToID int64) (bool, error)
	CountUnread(ctx context.Context, db *gorm.DB, userID int64) (int64, error)
}

var _ ChatRepository = &ChatRepositoryImpl{}

type ChatRepositoryImpl struct {
	Cfg *config.Config
}

func NewChatRepository(cfg *config.Config) *ChatRepositoryImpl {
	return &ChatRepositoryImpl{
		Cfg: cfg,
	}
}
