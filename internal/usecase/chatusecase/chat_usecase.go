package chatusecase

import (
	"context"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/outbound/cache"
	"github.com/Hidayathamir/storee/internal/outbound/repository"
	"github.com/Hidayathamir/storee/internal/outbound/storage"
	"gorm.io/gorm"
)

//go:generate moq -out=../../mock/MockUsecaseChat.go -pkg=mock . ChatUsecase

type ChatUsecase interface {
	Send(ctx context.Context, req dto.SendChatRequest) (dto.ChatResponse, error)
	SendPhoto(ctx context.Context, req dto.SendChatPhotoRequest) (dto.ChatResponse, error)
	GetPhoto(ctx context.Context, req dto.GetChatPhotoRequest) (dto.ChatPhotoResponse, error)
	ListConversations(ctx context.Context, req dto.ListConversationsRequest) (dto.ListConversationsResponse, error)
	GetThread(ctx context.Context, req dto.GetThreadRequest) (dto.ThreadResponse, error)
	MarkRead(ctx context.Context, req dto.MarkChatReadRequest) error
	Block(ctx context.Context, req dto.BlockChatRequest) error
	Unblock(ctx context.Context, req dto.BlockChatRequest) error
	UnreadCount(ctx context.Context, req dto.GetUnreadCountRequest) (dto.UnreadCountResponse, error)
}

var _ ChatUsecase = &ChatUsecaseImpl{}

type ChatUsecaseImpl struct {
	Config *config.Config
	DB     *gorm.DB

	ChatRepository      repository.ChatRepository
	UserRepository      repository.UserRepository
	ProductRepository   repository.ProductRepository
	ChatStorage         storage.ChatStorage
	ChatBlockRepository repository.ChatBlockRepository
	ChatPublisher       cache.ChatPublisher
}

func NewChatUsecase(
	Cfg *config.Config,
	DB *gorm.DB,
	ChatRepository repository.ChatRepository,
	UserRepository repository.UserRepository,
	ProductRepository repository.ProductRepository,
	ChatStorage storage.ChatStorage,
	ChatBlockRepository repository.ChatBlockRepository,
	ChatPublisher cache.ChatPublisher,
) *ChatUsecaseImpl {
	return &ChatUsecaseImpl{
		Config:              Cfg,
		DB:                  DB,
		ChatRepository:      ChatRepository,
		UserRepository:      UserRepository,
		ProductRepository:   ProductRepository,
		ChatStorage:         ChatStorage,
		ChatBlockRepository: ChatBlockRepository,
		ChatPublisher:       ChatPublisher,
	}
}
