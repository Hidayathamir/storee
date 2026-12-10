package savedusecase

import (
	"context"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/outbound/repository"
	"gorm.io/gorm"
)

//go:generate moq -out=../../mock/MockUsecaseSaved.go -pkg=mock . SavedUsecase

type SavedUsecase interface {
	Save(ctx context.Context, req dto.SaveImageRequest) error
	Unsave(ctx context.Context, req dto.UnsaveImageRequest) error
	List(ctx context.Context, req dto.SavedPostsRequest) (dto.SavedPostsResponse, error)
}

var _ SavedUsecase = &SavedUsecaseImpl{}

type SavedUsecaseImpl struct {
	Cfg *config.Config
	DB  *gorm.DB

	// repository
	SavedRepository repository.SavedRepository
	ImageRepository repository.ImageRepository
}

func NewSavedUsecase(
	Config *config.Config,
	DB *gorm.DB,

	// repository
	SavedRepository repository.SavedRepository,
	ImageRepository repository.ImageRepository,
) *SavedUsecaseImpl {
	return &SavedUsecaseImpl{
		Cfg: Config,
		DB:  DB,

		// repository
		SavedRepository: SavedRepository,
		ImageRepository: ImageRepository,
	}
}
