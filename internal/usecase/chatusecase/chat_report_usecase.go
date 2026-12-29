package chatusecase

import (
	"context"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/outbound/repository"
	"github.com/Hidayathamir/storee/internal/outbound/storage"
	"gorm.io/gorm"
)

//go:generate moq -out=../../mock/MockUsecaseChatReport.go -pkg=mock . ChatReportUsecase

// ChatReportUsecase handles the reports about chat messages. All methods except Create
// are for admins.
type ChatReportUsecase interface {
	Create(ctx context.Context, req dto.CreateChatReportRequest) (dto.ChatReportResponse, error)
	List(ctx context.Context, req dto.ListChatReportsRequest) (dto.ListChatReportsResponse, error)
	Get(ctx context.Context, req dto.ChatReportRequest) (dto.ChatReportDetailResponse, error)
	GetPhoto(ctx context.Context, req dto.GetChatReportPhotoRequest) (dto.ChatPhotoResponse, error)
	Resolve(ctx context.Context, req dto.ChatReportRequest) error
}

var _ ChatReportUsecase = &ChatReportUsecaseImpl{}

type ChatReportUsecaseImpl struct {
	Config *config.Config
	DB     *gorm.DB

	ChatReportRepository repository.ChatReportRepository
	ChatRepository       repository.ChatRepository
	UserRepository       repository.UserRepository
	ProductRepository    repository.ProductRepository
	ChatStorage          storage.ChatStorage
}

func NewChatReportUsecase(
	Cfg *config.Config,
	DB *gorm.DB,
	ChatReportRepository repository.ChatReportRepository,
	ChatRepository repository.ChatRepository,
	UserRepository repository.UserRepository,
	ProductRepository repository.ProductRepository,
	ChatStorage storage.ChatStorage,
) *ChatReportUsecaseImpl {
	return &ChatReportUsecaseImpl{
		Config:               Cfg,
		DB:                   DB,
		ChatReportRepository: ChatReportRepository,
		ChatRepository:       ChatRepository,
		UserRepository:       UserRepository,
		ProductRepository:    ProductRepository,
		ChatStorage:          ChatStorage,
	}
}
