package repository

import (
	"context"
	"time"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/pagination"
	"gorm.io/gorm"
)

//go:generate moq -out=../../mock/MockRepositoryOrder.go -pkg=mock . OrderRepository

type OrderRepository interface {
	CreateCheckout(ctx context.Context, db *gorm.DB, checkout *entity.Checkout) error
	Create(ctx context.Context, db *gorm.DB, order *entity.Order) error
	CreateItems(ctx context.Context, db *gorm.DB, itemList *entity.OrderItemList) error
	CreateItemOptions(ctx context.Context, db *gorm.DB, optionList *entity.OrderItemOptionList) error
	FindPageByUserID(ctx context.Context, db *gorm.DB, orderList *entity.OrderList, userID int64, cursor pagination.Cursor, hasCursor bool, limit int) error
	FindPage(ctx context.Context, db *gorm.DB, orderList *entity.OrderList, scope string, userID int64, status string, cursor pagination.Cursor, hasCursor bool, limit int) error
	FindByID(ctx context.Context, db *gorm.DB, order *entity.Order, id int64) error
	FindByIDForUpdate(ctx context.Context, db *gorm.DB, order *entity.Order, id int64) error
	FindByCheckoutIDForUpdate(ctx context.Context, db *gorm.DB, orderList *entity.OrderList, checkoutID int64) error
	UpdateStatus(ctx context.Context, db *gorm.DB, order *entity.Order, status string) error
	FindIDsOfBannedSellers(ctx context.Context, db *gorm.DB, ids *[]int64, status string, limit int, excludeIDs []int64) error
	CreateRefund(ctx context.Context, db *gorm.DB, refund *entity.Refund) error
	CreateReturn(ctx context.Context, db *gorm.DB, ret *entity.OrderReturn) error
	FindReturnByOrderID(ctx context.Context, db *gorm.DB, ret *entity.OrderReturn, orderID int64) error
	UpdateReturn(ctx context.Context, db *gorm.DB, ret *entity.OrderReturn) error
	SumSellerAmount(ctx context.Context, db *gorm.DB, sellerID int64, statuses []string) (int64, error)
	FindSellerDays(ctx context.Context, db *gorm.DB, days *[]entity.SellerDay, sellerID int64, since time.Time) error
	FindSellerBestProducts(ctx context.Context, db *gorm.DB, products *[]entity.SellerBestProduct, sellerID int64, since time.Time, limit int) error
	FindSellerToDo(ctx context.Context, db *gorm.DB, toDo *entity.SellerToDo, sellerID int64) error
	FindItemsByOrderID(ctx context.Context, db *gorm.DB, itemList *entity.OrderItemList, orderID int64) error
	FindDueIDs(ctx context.Context, db *gorm.DB, ids *[]int64, status string, due time.Time, limit int, excludeIDs []int64) error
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
