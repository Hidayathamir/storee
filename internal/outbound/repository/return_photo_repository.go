package repository

import (
	"context"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/entity"
	"gorm.io/gorm"
)

//go:generate moq -out=../../mock/MockRepositoryReturnPhoto.go -pkg=mock . ReturnPhotoRepository

type ReturnPhotoRepository interface {
	Create(ctx context.Context, db *gorm.DB, photo *entity.OrderReturnPhoto) error
	CountByOrderID(ctx context.Context, db *gorm.DB, orderID int64) (int64, error)
	FindByIDAndOrderID(ctx context.Context, db *gorm.DB, photo *entity.OrderReturnPhoto, id int64, orderID int64) error
}

var _ ReturnPhotoRepository = &ReturnPhotoRepositoryImpl{}

type ReturnPhotoRepositoryImpl struct {
	Config *config.Config
}

func NewReturnPhotoRepository(cfg *config.Config) *ReturnPhotoRepositoryImpl {
	return &ReturnPhotoRepositoryImpl{Config: cfg}
}
