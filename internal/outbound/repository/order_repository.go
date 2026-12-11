package repository

import (
	"context"
	"errors"
	"net/http"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/constant/column"
	"github.com/Hidayathamir/storee/pkg/constant/table"
	"github.com/Hidayathamir/storee/pkg/errkit"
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

func (r *OrderRepositoryImpl) Create(ctx context.Context, db *gorm.DB, order *entity.Order) error {
	err := db.WithContext(ctx).Omit("Address", "Items").Create(order).Error
	if err != nil {
		if isForeignKeyViolation(err) {
			err = errkit.SetCode(err, http.StatusNotFound)
		}
		return errkit.AddFuncName(err, "repository.(*OrderRepositoryImpl).Create")
	}
	return nil
}

func (r *OrderRepositoryImpl) CreateItems(ctx context.Context, db *gorm.DB, itemList *entity.OrderItemList) error {
	if len(*itemList) == 0 {
		return nil
	}
	err := db.WithContext(ctx).Omit("Options").Create(itemList).Error
	if err != nil {
		if isForeignKeyViolation(err) {
			err = errkit.SetCode(err, http.StatusNotFound)
		}
		return errkit.AddFuncName(err, "repository.(*OrderRepositoryImpl).CreateItems")
	}
	return nil
}

func (r *OrderRepositoryImpl) CreateItemOptions(ctx context.Context, db *gorm.DB, optionList *entity.OrderItemOptionList) error {
	if len(*optionList) == 0 {
		return nil
	}
	err := db.WithContext(ctx).Create(optionList).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*OrderRepositoryImpl).CreateItemOptions")
	}
	return nil
}

func (r *OrderRepositoryImpl) FindPageByUserID(ctx context.Context, db *gorm.DB, orderList *entity.OrderList, userID int64, cursor pagination.Cursor, hasCursor bool, limit int) error {
	query := db.WithContext(ctx).Table(table.Order).
		Preload("Items", func(db *gorm.DB) *gorm.DB {
			return db.Order(column.CreatedAt.Str()).Order(column.ID.Str())
		}).
		Preload("Items.Options", func(db *gorm.DB) *gorm.DB {
			return db.Order(column.ID.Str())
		}).
		Where(column.UserID.Eq(userID)).
		Order(column.CreatedAt.Desc()).
		Order(column.ID.Desc()).
		Limit(limit)
	if hasCursor {
		q, cAt, cID := column.KeysetBefore(cursor.CreatedAt, cursor.ID)
		query = query.Where(q, cAt, cID)
	}
	err := query.Find(orderList).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*OrderRepositoryImpl).FindPageByUserID")
	}
	return nil
}

func (r *OrderRepositoryImpl) FindByID(ctx context.Context, db *gorm.DB, order *entity.Order, id int64, userID int64) error {
	err := db.WithContext(ctx).
		Preload("Items", func(db *gorm.DB) *gorm.DB {
			return db.Order(column.CreatedAt.Str()).Order(column.ID.Str())
		}).
		Preload("Items.Options", func(db *gorm.DB) *gorm.DB {
			return db.Order(column.ID.Str())
		}).
		Where(column.ID.Eq(id)).
		Where(column.UserID.Eq(userID)).
		Take(order).Error
	if err != nil {
		err = errkit.SetCode(err, http.StatusNotFound)
		return errkit.AddFuncName(err, "repository.(*OrderRepositoryImpl).FindByID")
	}
	return nil
}

func (r *OrderRepositoryImpl) FindByIDForUpdate(ctx context.Context, db *gorm.DB, order *entity.Order, id int64) error {
	err := db.WithContext(ctx).Clauses(lockForUpdate()).
		Where(column.ID.Eq(id)).
		Take(order).Error
	if err != nil {
		err = errkit.SetCode(err, http.StatusNotFound)
		return errkit.AddFuncName(err, "repository.(*OrderRepositoryImpl).FindByIDForUpdate")
	}
	return nil
}

// The reason UpdateStatus guards on the current status is because a confirm racing another transition must fail loudly instead of overwriting it, so the caller can re-read and return the real state.
func (r *OrderRepositoryImpl) UpdateStatus(ctx context.Context, db *gorm.DB, order *entity.Order, status string) error {
	updates := map[string]any{column.Status.Str(): status}
	res := db.WithContext(ctx).Model(&entity.Order{}).
		Where(column.ID.Eq(order.ID)).
		Where(column.Status.Eq(order.Status)).
		Updates(updates)
	if res.Error != nil {
		return errkit.AddFuncName(res.Error, "repository.(*OrderRepositoryImpl).UpdateStatus")
	}
	if res.RowsAffected != 1 {
		err := errkit.SetMessage(errkit.SetCode(errors.New("order changed"), http.StatusConflict), "order changed")
		return errkit.AddFuncName(err, "repository.(*OrderRepositoryImpl).UpdateStatus")
	}
	order.Status = status
	return nil
}
