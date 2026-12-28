package repository

import (
	"context"
	"errors"
	"net/http"

	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/constant/column"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"gorm.io/gorm"
)

func (r *ProductVariantRepositoryImpl) Create(ctx context.Context, db *gorm.DB, variant *entity.ProductVariant) error {
	err := db.WithContext(ctx).Omit("Product").Create(variant).Error
	if err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			err = errkit.SetCode(err, http.StatusConflict)
		}
		if isForeignKeyViolation(err) {
			err = errkit.SetCode(err, http.StatusNotFound)
		}
		return errkit.AddFuncName(err, "repository.(*ProductVariantRepositoryImpl).Create")
	}
	return nil
}

func (r *ProductVariantRepositoryImpl) Update(ctx context.Context, db *gorm.DB, variant *entity.ProductVariant) error {
	err := db.WithContext(ctx).Omit("Options", "Product").Save(variant).Error
	if err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			err = errkit.SetCode(err, http.StatusConflict)
		}
		if isForeignKeyViolation(err) {
			err = errkit.SetCode(err, http.StatusNotFound)
		}
		return errkit.AddFuncName(err, "repository.(*ProductVariantRepositoryImpl).Update")
	}
	return nil
}

func (r *ProductVariantRepositoryImpl) ReplaceOptions(ctx context.Context, db *gorm.DB, variantID int64, options []entity.ProductVariantOption) error {
	q, arg := column.VariantID.Eq(variantID)
	if err := db.WithContext(ctx).Where(q, arg).Delete(&entity.ProductVariantOption{}).Error; err != nil {
		return errkit.AddFuncName(err, "repository.(*ProductVariantRepositoryImpl).ReplaceOptions")
	}
	if len(options) == 0 {
		return nil
	}
	for i := range options {
		options[i].VariantID = variantID
	}
	if err := db.WithContext(ctx).Create(&options).Error; err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			err = errkit.SetCode(err, http.StatusConflict)
		}
		return errkit.AddFuncName(err, "repository.(*ProductVariantRepositoryImpl).ReplaceOptions")
	}
	return nil
}

func (r *ProductVariantRepositoryImpl) Delete(ctx context.Context, db *gorm.DB, variant *entity.ProductVariant) error {
	err := db.WithContext(ctx).Delete(variant).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*ProductVariantRepositoryImpl).Delete")
	}
	return nil
}

func (r *ProductVariantRepositoryImpl) FindByID(ctx context.Context, db *gorm.DB, variant *entity.ProductVariant, id int64) error {
	err := db.WithContext(ctx).Preload("Options", func(db *gorm.DB) *gorm.DB {
		return db.Order(column.ID.Str())
	}).Where(column.ID.Eq(id)).Take(variant).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = errkit.SetCode(err, http.StatusNotFound)
		}
		return errkit.AddFuncName(err, "repository.(*ProductVariantRepositoryImpl).FindByID")
	}
	return nil
}

func (r *ProductVariantRepositoryImpl) FindByIDForUpdate(ctx context.Context, db *gorm.DB, variant *entity.ProductVariant, id int64) error {
	err := db.WithContext(ctx).Clauses(lockForUpdate()).Preload("Options", func(db *gorm.DB) *gorm.DB {
		return db.Order(column.ID.Str())
	}).Where(column.ID.Eq(id)).Take(variant).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = errkit.SetCode(err, http.StatusNotFound)
		}
		return errkit.AddFuncName(err, "repository.(*ProductVariantRepositoryImpl).FindByIDForUpdate")
	}
	return nil
}

func (r *ProductVariantRepositoryImpl) FindByProductID(ctx context.Context, db *gorm.DB, variantList *entity.ProductVariantList, productID int64) error {
	q, arg := column.ProductID.Eq(productID)
	err := db.WithContext(ctx).Preload("Options", func(db *gorm.DB) *gorm.DB {
		return db.Order(column.ID.Str())
	}).Where(q, arg).Order(column.CreatedAt.Str()).Order(column.ID.Str()).Find(variantList).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*ProductVariantRepositoryImpl).FindByProductID")
	}
	return nil
}

func (r *ProductVariantRepositoryImpl) FindMinPriceByProductID(ctx context.Context, db *gorm.DB, productID int64) (int64, bool, error) {
	var price *int64
	q, arg := column.ProductID.Eq(productID)
	err := db.WithContext(ctx).Model(&entity.ProductVariant{}).
		Where(q, arg).
		Select("MIN(" + column.Price.Str() + ") AS price").
		Scan(&price).Error
	if err != nil {
		return 0, false, errkit.AddFuncName(err, "repository.(*ProductVariantRepositoryImpl).FindMinPriceByProductID")
	}
	if price == nil {
		return 0, false, nil
	}
	return *price, true, nil
}

func (r *ProductVariantRepositoryImpl) DecrementStock(ctx context.Context, db *gorm.DB, variantID int64, quantity int64) error {
	if quantity <= 0 {
		err := errkit.SetMessage(errkit.SetCode(errors.New("quantity must be positive"), http.StatusBadRequest), "quantity must be positive")
		return errkit.AddFuncName(err, "repository.(*ProductVariantRepositoryImpl).DecrementStock")
	}

	idQuery, idArg := column.ID.Eq(variantID)
	stockQuery, stockArg := column.Stock.Gt(quantity - 1)
	res := db.WithContext(ctx).Model(&entity.ProductVariant{}).
		Where(idQuery, idArg).
		Where(stockQuery, stockArg).
		Update(column.Stock.Str(), gorm.Expr(column.Stock.Str()+" - ?", quantity))
	if res.Error != nil {
		return errkit.AddFuncName(res.Error, "repository.(*ProductVariantRepositoryImpl).DecrementStock")
	}
	if res.RowsAffected == 0 {
		err := errkit.SetMessage(errkit.SetCode(errors.New("insufficient stock"), http.StatusConflict), "insufficient stock")
		return errkit.AddFuncName(err, "repository.(*ProductVariantRepositoryImpl).DecrementStock")
	}
	return nil
}

func (r *ProductVariantRepositoryImpl) DeleteByProductID(ctx context.Context, db *gorm.DB, productID int64) error {
	q, arg := column.ProductID.Eq(productID)
	// The reason the rows are locked in id order first is because a checkout takes the same order, and an unordered delete could deadlock with it.
	ids := []int64{}
	err := db.WithContext(ctx).Model(&entity.ProductVariant{}).Clauses(lockForUpdate()).Where(q, arg).Order(column.ID.Str()).Pluck(column.ID.Str(), &ids).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*ProductVariantRepositoryImpl).DeleteByProductID")
	}
	err = db.WithContext(ctx).Where(q, arg).Delete(&entity.ProductVariant{}).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*ProductVariantRepositoryImpl).DeleteByProductID")
	}
	return nil
}

// IncrementStock returns units to a variant. It mirrors DecrementStock:
// qty<=0 is a 400, and an unscoped update lets soft-deleted variants still
// accept the return so a cancel never strands on catalogue cleanup.
func (r *ProductVariantRepositoryImpl) IncrementStock(ctx context.Context, db *gorm.DB, variantID int64, quantity int64) error {
	if quantity <= 0 {
		err := errkit.SetMessage(errkit.SetCode(errors.New("quantity must be positive"), http.StatusBadRequest), "quantity must be positive")
		return errkit.AddFuncName(err, "repository.(*ProductVariantRepositoryImpl).IncrementStock")
	}

	idQuery, idArg := column.ID.Eq(variantID)
	res := db.WithContext(ctx).Unscoped().Model(&entity.ProductVariant{}).
		Where(idQuery, idArg).
		Update(column.Stock.Str(), gorm.Expr(column.Stock.Str()+" + ?", quantity))
	if res.Error != nil {
		return errkit.AddFuncName(res.Error, "repository.(*ProductVariantRepositoryImpl).IncrementStock")
	}
	if res.RowsAffected == 0 {
		err := errkit.SetMessage(errkit.SetCode(errors.New("variant not found"), http.StatusConflict), "variant not found")
		return errkit.AddFuncName(err, "repository.(*ProductVariantRepositoryImpl).IncrementStock")
	}
	return nil
}
