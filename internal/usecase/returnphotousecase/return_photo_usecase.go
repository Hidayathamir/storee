package returnphotousecase

import (
	"context"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/outbound/repository"
	"github.com/Hidayathamir/storee/internal/outbound/storage"
	"gorm.io/gorm"
)

//go:generate moq -out=../../mock/MockUsecaseReturnPhoto.go -pkg=mock . ReturnPhotoUsecase

// ReturnPhotoUsecase keeps the photos of a return request. They are private.
type ReturnPhotoUsecase interface {
	Add(ctx context.Context, req dto.AddReturnPhotoRequest) (dto.AddReturnPhotoResponse, error)
	Get(ctx context.Context, req dto.GetReturnPhotoRequest) (dto.PhotoResponse, error)
}

var _ ReturnPhotoUsecase = &ReturnPhotoUsecaseImpl{}

type ReturnPhotoUsecaseImpl struct {
	Config *config.Config
	DB     *gorm.DB

	ReturnPhotoRepository repository.ReturnPhotoRepository
	OrderRepository       repository.OrderRepository
	ReturnStorage         storage.ReturnStorage
}

func NewReturnPhotoUsecase(
	Cfg *config.Config,
	DB *gorm.DB,
	ReturnPhotoRepository repository.ReturnPhotoRepository,
	OrderRepository repository.OrderRepository,
	ReturnStorage storage.ReturnStorage,
) *ReturnPhotoUsecaseImpl {
	return &ReturnPhotoUsecaseImpl{
		Config: Cfg,
		DB:     DB,

		ReturnPhotoRepository: ReturnPhotoRepository,
		OrderRepository:       OrderRepository,
		ReturnStorage:         ReturnStorage,
	}
}
