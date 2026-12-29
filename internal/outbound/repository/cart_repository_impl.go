package repository

import (
	"context"
	"errors"
	"net/http"

	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/constant/column"
	"github.com/Hidayathamir/storee/pkg/constant/table"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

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
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = errkit.SetCode(err, http.StatusNotFound)
		}
		return errkit.AddFuncName(err, "repository.(*CartRepositoryImpl).FindOrCreateByUserID")
	}
	return nil
}

func (r *CartRepositoryImpl) FindByUserID(ctx context.Context, db *gorm.DB, cart *entity.Cart, userID int64) error {
	err := db.WithContext(ctx).Where(column.UserID.Eq(userID)).Take(cart).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = errkit.SetCode(err, http.StatusNotFound)
		}
		return errkit.AddFuncName(err, "repository.(*CartRepositoryImpl).FindByUserID")
	}
	return nil
}

func (r *CartRepositoryImpl) FindItemByID(ctx context.Context, db *gorm.DB, item *entity.CartItem, id int64, userID int64) error {
	err := db.WithContext(ctx).Joins("JOIN "+table.Cart+" ON "+table.Cart+"."+column.ID.Str()+" = "+table.CartItem+"."+column.CartID.Str()+" AND "+table.Cart+"."+column.UserID.Str()+" = ?", userID).Where(table.CartItem+"."+column.ID.Str()+" = ?", id).Take(item).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = errkit.SetCode(err, http.StatusNotFound)
		}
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
		return db.Preload("Seller").Preload("Images", func(db *gorm.DB) *gorm.DB {
			return db.Order(column.Position.Str()).Order(column.ID.Str())
		})
	}).Where(q, arg).Find(&variantList).Error; err != nil {
		return errkit.AddFuncName(err, "repository.(*CartRepositoryImpl).AttachLiveData")
	}
	variantByID := make(map[int64]*entity.ProductVariant, len(variantList))
	for i := range variantList {
		// The reason a draft product hides its variant is because buyers may only see and buy active products.
		if variantList[i].Product == nil || variantList[i].Product.Status != entity.ProductStatusActive {
			continue
		}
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
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = errkit.SetCode(err, http.StatusNotFound)
		}
		return errkit.AddFuncName(err, "repository.(*CartRepositoryImpl).FindByUserIDForUpdate")
	}
	return nil
}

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
