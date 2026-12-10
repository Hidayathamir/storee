package hashtagusecase

import (
	"context"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/outbound/repository"
	"gorm.io/gorm"
)

//go:generate moq -out=../../mock/MockUsecaseHashtag.go -pkg=mock . HashtagUsecase

type HashtagUsecase interface {
	SyncImageHashtags(ctx context.Context, db *gorm.DB, req dto.SyncImageHashtagsRequest) error
	RemoveImageHashtags(ctx context.Context, db *gorm.DB, req dto.RemoveImageHashtagsRequest) error
	GetImagesByTag(ctx context.Context, req dto.HashtagImagesRequest) (dto.HashtagImagesResponse, error)
}

var _ HashtagUsecase = &HashtagUsecaseImpl{}

type HashtagUsecaseImpl struct {
	Cfg *config.Config
	DB  *gorm.DB

	// repository
	HashtagRepository repository.HashtagRepository
}

func NewHashtagUsecase(
	Config *config.Config,
	DB *gorm.DB,

	// repository
	HashtagRepository repository.HashtagRepository,
) *HashtagUsecaseImpl {
	return &HashtagUsecaseImpl{
		Cfg: Config,
		DB:  DB,

		// repository
		HashtagRepository: HashtagRepository,
	}
}
