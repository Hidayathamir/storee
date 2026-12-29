package repository

import (
	"context"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/entity"
	"gorm.io/gorm"
)

//go:generate moq -out=../../mock/MockRepositoryChatBlock.go -pkg=mock . ChatBlockRepository

type ChatBlockRepository interface {
	Create(ctx context.Context, db *gorm.DB, block *entity.ChatBlock) error
	Delete(ctx context.Context, db *gorm.DB, blockerID int64, blockedID int64) error
	FindBetween(ctx context.Context, db *gorm.DB, blockList *entity.ChatBlockList, userID int64, peerID int64) error
}

var _ ChatBlockRepository = &ChatBlockRepositoryImpl{}

type ChatBlockRepositoryImpl struct {
	Cfg *config.Config
}

func NewChatBlockRepository(cfg *config.Config) *ChatBlockRepositoryImpl {
	return &ChatBlockRepositoryImpl{
		Cfg: cfg,
	}
}
