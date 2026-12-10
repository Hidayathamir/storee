package storyusecase

import (
	"context"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/outbound/repository"
	"github.com/Hidayathamir/storee/internal/outbound/storage"
	"gorm.io/gorm"
)

//go:generate moq -out=../../mock/MockUsecaseStory.go -pkg=mock . StoryUsecase

type StoryUsecase interface {
	Create(ctx context.Context, req dto.CreateStoryRequest) (dto.StoryResponse, error)
	List(ctx context.Context) (dto.StoriesResponse, error)
	GetByUserID(ctx context.Context, req dto.GetUserStoriesRequest) (dto.UserStoriesResponse, error)
	MarkSeen(ctx context.Context, req dto.MarkStorySeenRequest) error
	GetViewers(ctx context.Context, req dto.StoryViewersRequest) (dto.StoryViewersResponse, error)
	Delete(ctx context.Context, req dto.DeleteStoryRequest) error
}

var _ StoryUsecase = &StoryUsecaseImpl{}

type StoryUsecaseImpl struct {
	Cfg *config.Config
	DB  *gorm.DB

	// repository
	StoryRepository     repository.StoryRepository
	StoryViewRepository repository.StoryViewRepository
	UserRepository      repository.UserRepository

	// storage
	S3Client storage.S3Client
}

func NewStoryUsecase(
	Config *config.Config,
	DB *gorm.DB,

	// repository
	StoryRepository repository.StoryRepository,
	StoryViewRepository repository.StoryViewRepository,
	UserRepository repository.UserRepository,

	// storage
	S3Client storage.S3Client,
) *StoryUsecaseImpl {
	return &StoryUsecaseImpl{
		Cfg: Config,
		DB:  DB,

		// repository
		StoryRepository:     StoryRepository,
		StoryViewRepository: StoryViewRepository,
		UserRepository:      UserRepository,

		// storage
		S3Client: S3Client,
	}
}
