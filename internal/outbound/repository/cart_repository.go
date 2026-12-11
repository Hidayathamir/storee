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
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

//go:generate moq -out=../../mock/MockRepositoryCart.go -pkg=mock . CartRepository

type CartRepository interface {
	FindOrCreateByUserID(ctx context.Context, db *gorm.DB, cart *entity.Cart, userID int64) error
	FindByUserID(ctx context.Context, db *gorm.DB, cart *entity.Cart, userID int64) error
	FindItemByID(ctx context.Context, db *gorm.DB, item *entity.CartItem, id int64, userID int64) error
	FindItemByCartAndVariant(ctx context.Context, db *gorm.DB, item *entity.CartItem, cartID int64, variantID int64) error
	UpsertItem(ctx context.Context, db *gorm.DB, item *entity.CartItem) error
	UpdateItem(ctx context.Context, db *gorm.DB, item *entity.CartItem) error
	DeleteItem(ctx context.Context, db *gorm.DB, item *entity.CartItem) error
	FindItemsByCartID(ctx context.Context, db *gorm.DB, itemList *entity.CartItemList, cartID int64) error
	AttachLiveData(ctx context.Context, db *gorm.DB, itemList *entity.CartItemList) error
	FindByUserIDForUpdate(ctx context.Context, db *gorm.DB, cart *entity.Cart, userID int64) error
	ClearItemsByCartID(ctx context.Context, db *gorm.DB, itemList *entity.CartItemList) error
}

var _ CartRepository = &CartRepositoryImpl{}

type CartRepositoryImpl struct {
	Cfg *config.Config
}

func NewCartRepository(cfg *config.Config) *CartRepositoryImpl {
	return &CartRepositoryImpl{
		Cfg: cfg,
	}
}

// The reason FindOrCreateByUserID inserts with ON CONFLICT DO NOTHING and
// then reloads is because two concurrent first-adds for a new user would
// otherwise both miss the pre-check and one would fail on the unique
// user index instead of reusing the cart the winner created.
func (r *CartRepositoryImpl) FindOrCreateByUserID(ctx context.Context, db *gorm.DB, cart *entity.Cart, userID int64) error {
	cart.UserID = userID
	err := db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: column.UserID.Str()}},
		DoNothing: true,
	}).Create(cart).Error
	if err != nil {
		if isForeignKeyViolation(err) {
			err = errkit.SetCode(err, http.StatusNotFound)
		}
		return errkit.AddFuncName(err, "repository.(*CartRepositoryImpl).FindOrCreateByUserID")
	}
	if cart.ID != 0 {
		return nil
	}
	err = db.WithContext(ctx).Where(column.UserID.Eq(userID)).Take(cart).Error
	if err != nil {
		err = errkit.SetCode(err, http.StatusNotFound)
		return errkit.AddFuncName(err, "repository.(*CartRepositoryImpl).FindOrCreateByUserID")
	}
	return nil
}

func (r *CartRepositoryImpl) FindByUserID(ctx context.Context, db *gorm.DB, cart *entity.Cart, userID int64) error {
	err := db.WithContext(ctx).Where(column.UserID.Eq(userID)).Take(cart).Error
	if err != nil {
		err = errkit.SetCode(err, http.StatusNotFound)
		return errkit.AddFuncName(err, "repository.(*CartRepositoryImpl).FindByUserID")
	}
	return nil
}

func (r *CartRepositoryImpl) FindItemByID(ctx context.Context, db *gorm.DB, item *entity.CartItem, id int64, userID int64) error {
	err := db.WithContext(ctx).Joins("JOIN "+table.Cart+" ON "+table.Cart+"."+column.ID.Str()+" = "+table.CartItem+"."+column.CartID.Str()+" AND "+table.Cart+"."+column.UserID.Str()+" = ?", userID).Where(table.CartItem+"."+column.ID.Str()+" = ?", id).Take(item).Error
	if err != nil {
		err = errkit.SetCode(err, http.StatusNotFound)
		return errkit.AddFuncName(err, "repository.(*CartRepositoryImpl).FindItemByID")
	}
	return nil
}

func (r *CartRepositoryImpl) FindItemByCartAndVariant(ctx context.Context, db *gorm.DB, item *entity.CartItem, cartID int64, variantID int64) error {
	cartQuery, cartArg := column.CartID.Eq(cartID)
	variantQuery, variantArg := column.VariantID.Eq(variantID)
	err := db.WithContext(ctx).Clauses(lockForUpdate()).Where(cartQuery, cartArg).Where(variantQuery, variantArg).Take(item).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*CartRepositoryImpl).FindItemByCartAndVariant")
	}
	return nil
}

// The reason UpsertItem increments in the database is because two
// concurrent first-adds of one variant can both miss the existing-row
// check, so the unique cart+variant index must merge them atomically
// instead of failing the loser with a duplicate-key error.
func (r *CartRepositoryImpl) UpsertItem(ctx context.Context, db *gorm.DB, item *entity.CartItem) error {
	err := db.WithContext(ctx).Omit("Variant").Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: column.CartID.Str()}, {Name: column.VariantID.Str()}},
		TargetWhere: clause.Where{Exprs: []clause.Expression{
			clause.Expr{SQL: column.DeletedAt.IsNull()},
		}},
		DoUpdates: clause.Assignments(map[string]any{
			column.Quantity.Str(): gorm.Expr(table.CartItem + "." + column.Quantity.Str() + " + EXCLUDED." + column.Quantity.Str()),
		}),
	}).Create(item).Error
	if err != nil {
		if isForeignKeyViolation(err) {
			err = errkit.SetCode(err, http.StatusNotFound)
		}
		return errkit.AddFuncName(err, "repository.(*CartRepositoryImpl).UpsertItem")
	}
	return nil
}

// The reason UpdateItem is a guarded column update instead of Save is
// because Save can write a soft-deleted row back to life when a remove
// lands between the ownership read and this write.
func (r *CartRepositoryImpl) UpdateItem(ctx context.Context, db *gorm.DB, item *entity.CartItem) error {
	idQuery, idArg := column.ID.Eq(item.ID)
	res := db.WithContext(ctx).Model(&entity.CartItem{}).
		Where(idQuery, idArg).
		Where(column.DeletedAt.IsNull()).
		Update(column.Quantity.Str(), item.Quantity)
	if res.Error != nil {
		return errkit.AddFuncName(res.Error, "repository.(*CartRepositoryImpl).UpdateItem")
	}
	if res.RowsAffected == 0 {
		err := errkit.SetMessage(errkit.SetCode(errors.New("cart item not found"), http.StatusNotFound), "cart item not found")
		return errkit.AddFuncName(err, "repository.(*CartRepositoryImpl).UpdateItem")
	}
	return nil
}

func (r *CartRepositoryImpl) DeleteItem(ctx context.Context, db *gorm.DB, item *entity.CartItem) error {
	res := db.WithContext(ctx).Delete(item)
	if res.Error != nil {
		return errkit.AddFuncName(res.Error, "repository.(*CartRepositoryImpl).DeleteItem")
	}
	if res.RowsAffected == 0 {
		err := errkit.SetMessage(errkit.SetCode(errors.New("cart item not found"), http.StatusNotFound), "cart item not found")
		return errkit.AddFuncName(err, "repository.(*CartRepositoryImpl).DeleteItem")
	}
	return nil
}

func (r *CartRepositoryImpl) FindItemsByCartID(ctx context.Context, db *gorm.DB, itemList *entity.CartItemList, cartID int64) error {
	q, arg := column.CartID.Eq(cartID)
	err := db.WithContext(ctx).Where(q, arg).Order(column.CreatedAt.Str()).Order(column.ID.Str()).Find(itemList).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*CartRepositoryImpl).FindItemsByCartID")
	}
	return nil
}

// The reason AttachLiveData preloads variants and products in a second
// step is because a cart read must stay ordered by cart row while still
// showing live name, price, stock, and image instead of snapshot values.
func (r *CartRepositoryImpl) AttachLiveData(ctx context.Context, db *gorm.DB, itemList *entity.CartItemList) error {
	if len(*itemList) == 0 {
		return nil
	}
	variantIDs := make([]int64, 0, len(*itemList))
	for _, item := range *itemList {
		variantIDs = append(variantIDs, item.VariantID)
	}
	variantList := entity.ProductVariantList{}
	q, arg := column.ID.In(variantIDs)
	if err := db.WithContext(ctx).Preload("Options", func(db *gorm.DB) *gorm.DB {
		return db.Order(column.ID.Str())
	}).Preload("Product", func(db *gorm.DB) *gorm.DB {
		return db.Preload("Images", func(db *gorm.DB) *gorm.DB {
			return db.Order(column.Position.Str()).Order(column.ID.Str())
		})
	}).Where(q, arg).Find(&variantList).Error; err != nil {
		return errkit.AddFuncName(err, "repository.(*CartRepositoryImpl).AttachLiveData")
	}
	variantByID := make(map[int64]*entity.ProductVariant, len(variantList))
	for i := range variantList {
		variantByID[variantList[i].ID] = &variantList[i]
	}
	for i := range *itemList {
		(*itemList)[i].Variant = variantByID[(*itemList)[i].VariantID]
	}
	return nil
}

func (r *CartRepositoryImpl) FindByUserIDForUpdate(ctx context.Context, db *gorm.DB, cart *entity.Cart, userID int64) error {
	err := db.WithContext(ctx).Clauses(lockForUpdate()).Where(column.UserID.Eq(userID)).Take(cart).Error
	if err != nil {
		err = errkit.SetCode(err, http.StatusNotFound)
		return errkit.AddFuncName(err, "repository.(*CartRepositoryImpl).FindByUserIDForUpdate")
	}
	return nil
}

// The reason ClearItemsByCartID re-checks each row's quantity while
// deleting is because the row lock on the cart alone cannot stop a
// quantity update, so a racing edit must abort checkout instead of
// being silently cleared with the snapshotted rows.
func (r *CartRepositoryImpl) ClearItemsByCartID(ctx context.Context, db *gorm.DB, itemList *entity.CartItemList) error {
	for _, item := range *itemList {
		idQuery, idArg := column.ID.Eq(item.ID)
		qtyQuery, qtyArg := column.Quantity.Eq(item.Quantity)
		res := db.WithContext(ctx).Where(idQuery, idArg).Where(qtyQuery, qtyArg).Delete(&entity.CartItem{})
		if res.Error != nil {
			return errkit.AddFuncName(res.Error, "repository.(*CartRepositoryImpl).ClearItemsByCartID")
		}
		if res.RowsAffected != 1 {
			err := errkit.SetMessage(errkit.SetCode(errors.New("cart changed during checkout"), http.StatusConflict), "cart changed during checkout")
			return errkit.AddFuncName(err, "repository.(*CartRepositoryImpl).ClearItemsByCartID")
		}
	}
	return nil
}
