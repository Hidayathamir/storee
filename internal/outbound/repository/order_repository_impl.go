package repository

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/Hidayathamir/storee/internal/dto"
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
	err := db.WithContext(ctx).Omit("Address", "Items", "Seller", "Checkout", "Refund", "Return").Create(order).Error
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

// FindPage lists the orders that the user bought (scope buyer), the orders with
// items that the user sells (scope seller), or every order (scope all). Status is
// an exact filter when it is not empty.
func (r *OrderRepositoryImpl) FindPage(ctx context.Context, db *gorm.DB, orderList *entity.OrderList, scope string, userID int64, status string, cursor pagination.Cursor, hasCursor bool, limit int) error {
	query := db.WithContext(ctx).Table(table.Order).
		Preload("Items", func(db *gorm.DB) *gorm.DB {
			return db.Order(column.CreatedAt.Str()).Order(column.ID.Str())
		}).
		Preload("Items.Options", func(db *gorm.DB) *gorm.DB {
			return db.Order(column.ID.Str())
		}).
		Preload("Seller", publicProfile).
		Preload("Refund").
		Preload("Return.Photos", func(db *gorm.DB) *gorm.DB {
			return db.Order(column.ID.Str())
		}).
		Order(column.CreatedAt.Desc()).
		Order(column.ID.Desc()).
		Limit(limit)
	switch scope {
	case dto.ListOrdersScopeAll:
	case dto.ListOrdersScopeSeller:
		// The reason the seller scope joins via order_items.seller_id is because
		// the snapshot column records each line's seller at purchase time.
		sellerQuery, sellerArg := column.SellerID.Eq(userID)
		itemSubquery := db.Session(&gorm.Session{NewDB: true}).Model(&entity.OrderItem{}).
			Select(column.OrderID.Str()).
			Where(sellerQuery, sellerArg)
		orderQuery, orderArg := column.ID.InSubquery(itemSubquery)
		query = query.Where(orderQuery, orderArg)
	default:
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
		Preload("Refund").
		Preload("Return.Photos", func(db *gorm.DB) *gorm.DB {
			return db.Order(column.ID.Str())
		}).
		Preload("Checkout").
		Preload("Checkout.Orders", checkoutOrders).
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

// UpdateStatus moves a locked order to status and saves order.ExpiresAt, the
// deadline of the new status.
func (r *OrderRepositoryImpl) UpdateStatus(ctx context.Context, db *gorm.DB, order *entity.Order, status string) error {
	updates := map[string]any{column.Status.Str(): status, column.ExpiresAt.Str(): order.ExpiresAt}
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

// FindDueIDs lists the orders in status whose deadline is at or before due, in
// deadline order. It only peeks: the transaction of each order locks and checks the
// row again, so racing ticks and requests stay safe.
func (r *OrderRepositoryImpl) FindDueIDs(ctx context.Context, db *gorm.DB, ids *[]int64, status string, due time.Time, limit int, excludeIDs []int64) error {
	statusQuery, statusArg := column.Status.Eq(status)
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
		return errkit.AddFuncName(err, "repository.(*OrderRepositoryImpl).FindDueIDs")
	}
	return nil
}

func (r *OrderRepositoryImpl) CreateRefund(ctx context.Context, db *gorm.DB, refund *entity.Refund) error {
	if refund.Amount == 0 {
		// The reason a zero refund is skipped is because a voucher can pay a whole order, and then the buyer paid nothing.
		return nil
	}
	if err := db.WithContext(ctx).Create(refund).Error; err != nil {
		return errkit.AddFuncName(err, "repository.(*OrderRepositoryImpl).CreateRefund")
	}
	return nil
}

func (r *OrderRepositoryImpl) CreateReturn(ctx context.Context, db *gorm.DB, ret *entity.OrderReturn) error {
	if err := db.WithContext(ctx).Create(ret).Error; err != nil {
		return errkit.AddFuncName(err, "repository.(*OrderRepositoryImpl).CreateReturn")
	}
	return nil
}

func (r *OrderRepositoryImpl) FindReturnByOrderID(ctx context.Context, db *gorm.DB, ret *entity.OrderReturn, orderID int64) error {
	query, arg := column.OrderID.Eq(orderID)
	err := db.WithContext(ctx).Where(query, arg).Take(ret).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = errkit.SetCode(err, http.StatusNotFound)
		}
		return errkit.AddFuncName(err, "repository.(*OrderRepositoryImpl).FindReturnByOrderID")
	}
	return nil
}

// UpdateReturn saves the answers of the seller and the admin, and the decision.
func (r *OrderRepositoryImpl) UpdateReturn(ctx context.Context, db *gorm.DB, ret *entity.OrderReturn) error {
	err := db.WithContext(ctx).Model(&entity.OrderReturn{}).
		Where(column.ID.Eq(ret.ID)).
		Updates(map[string]any{column.SellerNote.Str(): ret.SellerNote, column.AdminNote.Str(): ret.AdminNote, column.Decision.Str(): ret.Decision}).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*OrderRepositoryImpl).UpdateReturn")
	}
	return nil
}

// SumSellerAmount adds what the seller gets for the orders in statuses.
func (r *OrderRepositoryImpl) SumSellerAmount(ctx context.Context, db *gorm.DB, sellerID int64, statuses []string) (int64, error) {
	var sum int64
	sellerQuery, sellerArg := column.SellerID.Eq(sellerID)
	statusQuery, statusArg := column.Status.In(statuses)
	err := db.WithContext(ctx).Table(table.Order).
		Where(sellerQuery, sellerArg).
		Where(statusQuery, statusArg).
		Select("coalesce(sum(" + column.SellerAmount.Str() + "), 0)::bigint").
		Scan(&sum).Error
	if err != nil {
		return 0, errkit.AddFuncName(err, "repository.(*OrderRepositoryImpl).SumSellerAmount")
	}
	return sum, nil
}

func publicProfile(db *gorm.DB) *gorm.DB {
	return db.Unscoped().Select(column.ID.Str(), column.Username.Str(), column.Name.Str(), column.AvatarURL.Str())
}

func checkoutOrders(db *gorm.DB) *gorm.DB {
	return db.Select(column.ID.Str(), column.CheckoutID.Str()).Order(column.ID.Str())
}

// FindIDsOfBannedSellers lists the orders in status whose seller is banned. Like
// FindDueIDs, it only peeks.
func (r *OrderRepositoryImpl) FindIDsOfBannedSellers(ctx context.Context, db *gorm.DB, ids *[]int64, status string, limit int, excludeIDs []int64) error {
	banned := db.Session(&gorm.Session{NewDB: true}).Unscoped().Model(&entity.User{}).
		Select(column.ID.Str()).
		Not(column.BannedAt.IsNull())
	query := db.WithContext(ctx).Table(table.Order).
		Where(column.Status.Eq(status)).
		Where(column.SellerID.InSubquery(banned))
	if len(excludeIDs) > 0 {
		query = query.Where(column.ID.NotIn(excludeIDs))
	}
	err := query.Order(column.ID.Str()).Limit(limit).Pluck(column.ID.Str(), ids).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*OrderRepositoryImpl).FindIDsOfBannedSellers")
	}
	return nil
}
