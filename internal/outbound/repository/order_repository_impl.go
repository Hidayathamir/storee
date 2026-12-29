package repository

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/constant/column"
	"github.com/Hidayathamir/storee/pkg/constant/table"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/pagination"
	"gorm.io/gorm"
)

func (r *OrderRepositoryImpl) CreateCheckout(ctx context.Context, db *gorm.DB, checkout *entity.Checkout) error {
	err := db.WithContext(ctx).Omit("Orders").Create(checkout).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*OrderRepositoryImpl).CreateCheckout")
	}
	return nil
}

func (r *OrderRepositoryImpl) Create(ctx context.Context, db *gorm.DB, order *entity.Order) error {
	err := db.WithContext(ctx).Omit("Address", "Items", "Seller", "Checkout").Create(order).Error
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

// FindPage lists orders for a buyer (sellerID nil) or orders containing a
// seller's items (sellerID set), optionally filtered by exact status.
func (r *OrderRepositoryImpl) FindPage(ctx context.Context, db *gorm.DB, orderList *entity.OrderList, userID int64, sellerID *int64, status string, cursor pagination.Cursor, hasCursor bool, limit int) error {
	query := db.WithContext(ctx).Table(table.Order).
		Preload("Items", func(db *gorm.DB) *gorm.DB {
			return db.Order(column.CreatedAt.Str()).Order(column.ID.Str())
		}).
		Preload("Items.Options", func(db *gorm.DB) *gorm.DB {
			return db.Order(column.ID.Str())
		}).
		Preload("Seller", publicProfile).
		Order(column.CreatedAt.Desc()).
		Order(column.ID.Desc()).
		Limit(limit)
	if sellerID != nil {
		// The reason the seller scope joins via order_items.seller_id is because
		// the snapshot column records each line's seller at purchase time.
		sellerQuery, sellerArg := column.SellerID.Eq(*sellerID)
		itemSubquery := db.Session(&gorm.Session{NewDB: true}).Model(&entity.OrderItem{}).
			Select(column.OrderID.Str()).
			Where(sellerQuery, sellerArg)
		orderQuery, orderArg := column.ID.InSubquery(itemSubquery)
		query = query.Where(orderQuery, orderArg)
	} else {
		userQuery, userArg := column.UserID.Eq(userID)
		// The reason only the buyer gets the checkout is because it names the buyer's orders at other shops.
		query = query.Where(userQuery, userArg).Preload("Checkout").Preload("Checkout.Orders", checkoutOrders)
	}
	if status != "" {
		// The reason status filters in SQL is because cursor pages must stay
		// dense; filtering after the limit would return short pages.
		statusQuery, statusArg := column.Status.Eq(status)
		query = query.Where(statusQuery, statusArg)
	}
	if hasCursor {
		q, cAt, cID := column.KeysetBefore(cursor.CreatedAt, cursor.ID)
		query = query.Where(q, cAt, cID)
	}
	err := query.Find(orderList).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*OrderRepositoryImpl).FindPage")
	}
	return nil
}

func (r *OrderRepositoryImpl) FindByID(ctx context.Context, db *gorm.DB, order *entity.Order, id int64) error {
	err := db.WithContext(ctx).
		Preload("Items", func(db *gorm.DB) *gorm.DB {
			return db.Order(column.CreatedAt.Str()).Order(column.ID.Str())
		}).
		Preload("Items.Options", func(db *gorm.DB) *gorm.DB {
			return db.Order(column.ID.Str())
		}).
		Preload("Seller", publicProfile).
		Preload("Checkout").
		Preload("Checkout.Orders", checkoutOrders).
		Preload("Address", func(db *gorm.DB) *gorm.DB {
			// The reason deleted rows are read is because the buyer can delete an address that an order still uses.
			return db.Unscoped()
		}).
		Where(column.ID.Eq(id)).
		Take(order).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = errkit.SetCode(err, http.StatusNotFound)
		}
		return errkit.AddFuncName(err, "repository.(*OrderRepositoryImpl).FindByID")
	}
	return nil
}

func (r *OrderRepositoryImpl) FindByIDForUpdate(ctx context.Context, db *gorm.DB, order *entity.Order, id int64) error {
	err := db.WithContext(ctx).Clauses(lockForUpdate()).
		Where(column.ID.Eq(id)).
		Take(order).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = errkit.SetCode(err, http.StatusNotFound)
		}
		return errkit.AddFuncName(err, "repository.(*OrderRepositoryImpl).FindByIDForUpdate")
	}
	return nil
}

// FindByCheckoutIDForUpdate locks all orders of one checkout in id order.
func (r *OrderRepositoryImpl) FindByCheckoutIDForUpdate(ctx context.Context, db *gorm.DB, orderList *entity.OrderList, checkoutID int64) error {
	query, arg := column.CheckoutID.Eq(checkoutID)
	err := db.WithContext(ctx).Clauses(lockForUpdate()).
		Where(query, arg).
		Order(column.ID.Str()).
		Find(orderList).Error
	if err == nil && len(*orderList) == 0 {
		err = errkit.SetCode(gorm.ErrRecordNotFound, http.StatusNotFound)
	}
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*OrderRepositoryImpl).FindByCheckoutIDForUpdate")
	}
	return nil
}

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

func (r *OrderRepositoryImpl) FindItemsByOrderID(ctx context.Context, db *gorm.DB, itemList *entity.OrderItemList, orderID int64) error {
	query, arg := column.OrderID.Eq(orderID)
	err := db.WithContext(ctx).
		Where(query, arg).
		Order(column.ID.Str()).
		Find(itemList).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*OrderRepositoryImpl).FindItemsByOrderID")
	}
	return nil
}

// FindExpiredPendingIDs lists due pending_payment order ids in deadline
// order. It only peeks: the cancel transaction re-locks and re-checks each
// row, so racing ticks/payments stay safe.
func (r *OrderRepositoryImpl) FindExpiredPendingIDs(ctx context.Context, db *gorm.DB, ids *[]int64, due time.Time, limit int, excludeIDs []int64) error {
	statusQuery, statusArg := column.Status.Eq(entity.OrderStatusPendingPayment)
	expQuery, expArg := column.ExpiresAt.Lte(due)
	query := db.WithContext(ctx).Table(table.Order).
		Where(statusQuery, statusArg).
		Where(expQuery, expArg)
	if len(excludeIDs) > 0 {
		idQuery, idArg := column.ID.NotIn(excludeIDs)
		query = query.Where(idQuery, idArg)
	}
	err := query.
		Order(column.ExpiresAt.Str()).
		Order(column.ID.Str()).
		Limit(limit).
		Pluck(column.ID.Str(), ids).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*OrderRepositoryImpl).FindExpiredPendingIDs")
	}
	return nil
}

func publicProfile(db *gorm.DB) *gorm.DB {
	return db.Unscoped().Select(column.ID.Str(), column.Username.Str(), column.Name.Str(), column.AvatarURL.Str())
}

func checkoutOrders(db *gorm.DB) *gorm.DB {
	return db.Select(column.ID.Str(), column.CheckoutID.Str()).Order(column.ID.Str())
}
