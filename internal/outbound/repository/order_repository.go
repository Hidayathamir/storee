package repository

import (
	"context"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/pagination"
	"gorm.io/gorm"
)

//go:generate moq -out=../../mock/MockRepositoryOrder.go -pkg=mock . OrderRepository

type OrderRepository interface {
	Create(ctx context.Context, db *gorm.DB, order *entity.Order) error
	CreateItems(ctx context.Context, db *gorm.DB, itemList *entity.OrderItemList) error
	CreateItemOptions(ctx context.Context, db *gorm.DB, optionList *entity.OrderItemOptionList) error
	FindPageByUserID(ctx context.Context, db *gorm.DB, orderList *entity.OrderList, userID int64, cursor pagination.Cursor, hasCursor bool, limit int) error
	FindByID(ctx context.Context, db *gorm.DB, order *entity.Order, id int64, userID int64) error
	FindByIDForUpdate(ctx context.Context, db *gorm.DB, order *entity.Order, id int64) error
	UpdateStatus(ctx context.Context, db *gorm.DB, order *entity.Order, status string) error
}

var _ OrderRepository = &OrderRepositoryImpl{}

type OrderRepositoryImpl struct {
	Cfg *config.Config
}

func NewOrderRepository(cfg *config.Config) *OrderRepositoryImpl {
	return &OrderRepositoryImpl{
		Cfg: cfg,
	}
}
