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

func (r *FlashSaleRepositoryImpl) Create(ctx context.Context, db *gorm.DB, sale *entity.FlashSale) error {
	err := db.WithContext(ctx).Create(sale).Error
	if err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			err = errkit.SetCode(err, http.StatusConflict)
		}
		if isForeignKeyViolation(err) {
			err = errkit.SetCode(err, http.StatusNotFound)
		}
		return errkit.AddFuncName(err, "repository.(*FlashSaleRepositoryImpl).Create")
	}
	return nil
}

func (r *FlashSaleRepositoryImpl) Update(ctx context.Context, db *gorm.DB, sale *entity.FlashSale) error {
	err := db.WithContext(ctx).Omit("Variants").Save(sale).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*FlashSaleRepositoryImpl).Update")
	}
	return nil
}

func (r *FlashSaleRepositoryImpl) Delete(ctx context.Context, db *gorm.DB, sale *entity.FlashSale) error {
	err := db.WithContext(ctx).Delete(sale).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*FlashSaleRepositoryImpl).Delete")
	}
	return nil
}

func (r *FlashSaleRepositoryImpl) FindByID(ctx context.Context, db *gorm.DB, sale *entity.FlashSale, id int64) error {
	err := db.WithContext(ctx).
		Preload("Variants", func(db *gorm.DB) *gorm.DB {
			return db.Order(column.ID.Str())
		}).
		Where(column.ID.Eq(id)).
		Take(sale).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = errkit.SetCode(err, http.StatusNotFound)
		}
		return errkit.AddFuncName(err, "repository.(*FlashSaleRepositoryImpl).FindByID")
	}
	return nil
}

func (r *FlashSaleRepositoryImpl) FindByIDForUpdate(ctx context.Context, db *gorm.DB, sale *entity.FlashSale, id int64) error {
	err := db.WithContext(ctx).Clauses(lockForUpdate()).
		Preload("Variants", func(db *gorm.DB) *gorm.DB {
			return db.Order(column.ID.Str())
		}).
		Where(column.ID.Eq(id)).
		Take(sale).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = errkit.SetCode(err, http.StatusNotFound)
		}
		return errkit.AddFuncName(err, "repository.(*FlashSaleRepositoryImpl).FindByIDForUpdate")
	}
	return nil
}

func (r *FlashSaleRepositoryImpl) FindPage(ctx context.Context, db *gorm.DB, saleList *entity.FlashSaleList, sellerID *int64, cursor pagination.Cursor, hasCursor bool, limit int) error {
	query := db.WithContext(ctx).Table(table.FlashSale).
		Preload("Variants", func(db *gorm.DB) *gorm.DB {
			return db.Order(column.ID.Str())
		}).
		Order(column.CreatedAt.Desc()).
		Order(column.ID.Desc()).
		Limit(limit)
	if sellerID != nil {
		sellerQuery, sellerArg := column.SellerID.Eq(*sellerID)
		query = query.Where(sellerQuery, sellerArg)
	}
	if hasCursor {
		q, cAt, cID := column.KeysetBefore(cursor.CreatedAt, cursor.ID)
		query = query.Where(q, cAt, cID)
	}
	err := query.Find(saleList).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*FlashSaleRepositoryImpl).FindPage")
	}
	return nil
}

func (r *FlashSaleRepositoryImpl) RedeemFlash(ctx context.Context, db *gorm.DB, linkID int64, quantity int64) error {
	if quantity <= 0 {
		err := errkit.SetMessage(errkit.SetCode(errors.New("quantity must be positive"), http.StatusBadRequest), "quantity must be positive")
		return errkit.AddFuncName(err, "repository.(*FlashSaleRepositoryImpl).RedeemFlash")
	}

	idQuery, idArg := column.ID.Eq(linkID)
	res := db.WithContext(ctx).Model(&entity.FlashSaleVariant{}).
		Where(idQuery, idArg).
		Where(column.FlashStock.Str()+" - "+column.FlashUsed.Str()+" >= ?", quantity).
		Update(column.FlashUsed.Str(), gorm.Expr(column.FlashUsed.Str()+" + ?", quantity))
	if res.Error != nil {
		return errkit.AddFuncName(res.Error, "repository.(*FlashSaleRepositoryImpl).RedeemFlash")
	}
	if res.RowsAffected == 0 {
		err := errkit.SetMessage(errkit.SetCode(errors.New("flash sale stock changed"), http.StatusConflict), "flash sale stock changed")
		return errkit.AddFuncName(err, "repository.(*FlashSaleRepositoryImpl).RedeemFlash")
	}
	return nil
}

func (r *FlashSaleRepositoryImpl) AttachActiveForVariants(ctx context.Context, db *gorm.DB, variantList *entity.ProductVariantList, now time.Time) error {
	if len(*variantList) == 0 {
		return nil
	}
	ids := make([]int64, 0, len(*variantList))
	for i := range *variantList {
		ids = append(ids, (*variantList)[i].ID)
	}
	vq, varg := column.VariantID.In(ids)
	sq1, sarg1 := column.StartsAt.Lt(now)
	sq2, sarg2 := column.EndsAt.Gt(now)
	type promoRow struct {
		ID         int64     `gorm:"column:id"`
		VariantID  int64     `gorm:"column:variant_id"`
		FlashPrice int64     `gorm:"column:flash_price"`
		FlashStock int64     `gorm:"column:flash_stock"`
		FlashUsed  int64     `gorm:"column:flash_used"`
		StartsAt   time.Time `gorm:"column:starts_at"`
		EndsAt     time.Time `gorm:"column:ends_at"`
	}
	rows := []promoRow{}
	err := db.WithContext(ctx).Model(&entity.FlashSaleVariant{}).
		Select(table.FlashSaleVariant+"."+column.ID.Str()+" AS "+column.ID.Str()+", "+
			table.FlashSaleVariant+"."+column.VariantID.Str()+" AS "+column.VariantID.Str()+", "+
			table.FlashSaleVariant+"."+column.FlashPrice.Str()+" AS "+column.FlashPrice.Str()+", "+
			table.FlashSaleVariant+"."+column.FlashStock.Str()+" AS "+column.FlashStock.Str()+", "+
			table.FlashSaleVariant+"."+column.FlashUsed.Str()+" AS "+column.FlashUsed.Str()+", "+
			table.FlashSale+"."+column.StartsAt.Str()+" AS "+column.StartsAt.Str()+", "+
			table.FlashSale+"."+column.EndsAt.Str()+" AS "+column.EndsAt.Str()).
		Joins("JOIN "+table.FlashSale+" ON "+table.FlashSale+"."+column.ID.Str()+" = "+table.FlashSaleVariant+"."+column.FlashSaleID.Str()+" AND "+table.FlashSale+"."+column.DeletedAt.Str()+" IS NULL").
		Where(vq, varg).
		Where(belowRegularPrice()).
		Where(column.FlashUsed.Str()+" < "+column.FlashStock.Str()).
		Where(sq1, sarg1).
		Where(sq2, sarg2).
		Order(table.FlashSale + "." + column.EndsAt.Str() + " ASC").
		Order(table.FlashSale + "." + column.ID.Str() + " ASC").
		Order(table.FlashSaleVariant + "." + column.ID.Str() + " ASC").
		Scan(&rows).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*FlashSaleRepositoryImpl).AttachActiveForVariants")
	}
	byVariant := make(map[int64]*promoRow, len(rows))
	for i := range rows {
		if _, ok := byVariant[rows[i].VariantID]; !ok {
			byVariant[rows[i].VariantID] = &rows[i]
		}
	}
	for i := range *variantList {
		if row, ok := byVariant[(*variantList)[i].ID]; ok {
			avail := row.FlashStock - row.FlashUsed
			(*variantList)[i].FlashSaleLinkID = &row.ID
			price := row.FlashPrice
			(*variantList)[i].FlashSalePriceVal = &price
			(*variantList)[i].FlashSaleAvailable = &avail
			(*variantList)[i].FlashSaleEndsAt = &row.EndsAt
		}
	}
	return nil
}

func (r *FlashSaleRepositoryImpl) AttachActiveForProducts(ctx context.Context, db *gorm.DB, productList *entity.ProductList, now time.Time) error {
	variantList := entity.ProductVariantList{}
	for _, product := range *productList {
		variantList = append(variantList, product.Variants...)
	}
	if err := r.AttachActiveForVariants(ctx, db, &variantList, now); err != nil {
		return errkit.AddFuncName(err, "repository.(*FlashSaleRepositoryImpl).AttachActiveForProducts")
	}
	start := 0
	for i := range *productList {
		end := start + len((*productList)[i].Variants)
		(*productList)[i].Variants = variantList[start:end:end]
		start = end
	}
	return nil
}

func (r *FlashSaleRepositoryImpl) FindActiveByVariantIDForUpdate(ctx context.Context, db *gorm.DB, variant *entity.ProductVariant, variantID int64, now time.Time) error {
	vq, varg := column.VariantID.Eq(variantID)
	sq1, sarg1 := column.StartsAt.Lt(now)
	sq2, sarg2 := column.EndsAt.Gt(now)
	type promoRow struct {
		ID         int64     `gorm:"column:id"`
		VariantID  int64     `gorm:"column:variant_id"`
		FlashPrice int64     `gorm:"column:flash_price"`
		FlashStock int64     `gorm:"column:flash_stock"`
		FlashUsed  int64     `gorm:"column:flash_used"`
		StartsAt   time.Time `gorm:"column:starts_at"`
		EndsAt     time.Time `gorm:"column:ends_at"`
	}
	row := promoRow{}
	err := db.WithContext(ctx).Model(&entity.FlashSaleVariant{}).
		Clauses(lockForUpdateOf(table.FlashSaleVariant)).
		Select(table.FlashSaleVariant+"."+column.ID.Str()+" AS "+column.ID.Str()+", "+
			table.FlashSaleVariant+"."+column.VariantID.Str()+" AS "+column.VariantID.Str()+", "+
			table.FlashSaleVariant+"."+column.FlashPrice.Str()+" AS "+column.FlashPrice.Str()+", "+
			table.FlashSaleVariant+"."+column.FlashStock.Str()+" AS "+column.FlashStock.Str()+", "+
			table.FlashSaleVariant+"."+column.FlashUsed.Str()+" AS "+column.FlashUsed.Str()+", "+
			table.FlashSale+"."+column.StartsAt.Str()+" AS "+column.StartsAt.Str()+", "+
			table.FlashSale+"."+column.EndsAt.Str()+" AS "+column.EndsAt.Str()).
		Joins("JOIN "+table.FlashSale+" ON "+table.FlashSale+"."+column.ID.Str()+" = "+table.FlashSaleVariant+"."+column.FlashSaleID.Str()+" AND "+table.FlashSale+"."+column.DeletedAt.Str()+" IS NULL").
		Where(vq, varg).
		Where(belowRegularPrice()).
		Where(column.FlashUsed.Str()+" < "+column.FlashStock.Str()).
		Where(sq1, sarg1).
		Where(sq2, sarg2).
		Order(table.FlashSale + "." + column.EndsAt.Str() + " ASC").
		Order(table.FlashSale + "." + column.ID.Str() + " ASC").
		Order(table.FlashSaleVariant + "." + column.ID.Str() + " ASC").
		Limit(1).
		Scan(&row).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*FlashSaleRepositoryImpl).FindActiveByVariantIDForUpdate")
	}
	if row.ID == 0 {
		return nil
	}
	avail := row.FlashStock - row.FlashUsed
	variant.FlashSaleLinkID = &row.ID
	price := row.FlashPrice
	variant.FlashSalePriceVal = &price
	variant.FlashSaleAvailable = &avail
	variant.FlashSaleEndsAt = &row.EndsAt
	return nil
}

func (r *FlashSaleRepositoryImpl) AttachActiveForVariantsForUpdate(ctx context.Context, db *gorm.DB, variantList *entity.ProductVariantList, now time.Time) error {
	for i := range *variantList {
		if err := r.FindActiveByVariantIDForUpdate(ctx, db, &(*variantList)[i], (*variantList)[i].ID, now); err != nil {
			return errkit.AddFuncName(err, "repository.(*FlashSaleRepositoryImpl).AttachActiveForVariantsForUpdate")
		}
	}
	return nil
}

// ReleaseFlash returns flash units to a sale pool. The flash_used>=qty
// guard mirrors RedeemFlash: 0 rows means the pool state contradicts the
// order snapshot (inconsistency), so the cancel transaction aborts with
// 409 instead of silently leaking or double-returning.
func (r *FlashSaleRepositoryImpl) ReleaseFlash(ctx context.Context, db *gorm.DB, linkID int64, quantity int64) error {
	if quantity <= 0 {
		err := errkit.SetMessage(errkit.SetCode(errors.New("quantity must be positive"), http.StatusBadRequest), "quantity must be positive")
		return errkit.AddFuncName(err, "repository.(*FlashSaleRepositoryImpl).ReleaseFlash")
	}

	idQuery, idArg := column.ID.Eq(linkID)
	res := db.WithContext(ctx).Model(&entity.FlashSaleVariant{}).
		Where(idQuery, idArg).
		Where(column.FlashUsed.Str()+" >= ?", quantity).
		Update(column.FlashUsed.Str(), gorm.Expr(column.FlashUsed.Str()+" - ?", quantity))
	if res.Error != nil {
		return errkit.AddFuncName(res.Error, "repository.(*FlashSaleRepositoryImpl).ReleaseFlash")
	}
	if res.RowsAffected == 0 {
		err := errkit.SetMessage(errkit.SetCode(errors.New("flash sale stock changed"), http.StatusConflict), "flash sale stock changed")
		return errkit.AddFuncName(err, "repository.(*FlashSaleRepositoryImpl).ReleaseFlash")
	}
	return nil
}

// FindOverlapping returns the variants of the sale that are in another sale at the same time.
func (r *FlashSaleRepositoryImpl) FindOverlapping(ctx context.Context, db *gorm.DB, variantIDs *[]int64, sale entity.FlashSale) error {
	ids := make([]int64, 0, len(sale.Variants))
	for _, variant := range sale.Variants {
		ids = append(ids, variant.VariantID)
	}
	sameTime := db.Model(&entity.FlashSale{}).Select(column.ID.Str()).
		Where(column.ID.Str()+" <> ?", sale.ID).
		Where(column.StartsAt.Lt(sale.EndsAt)).
		Where(column.EndsAt.Gt(sale.StartsAt))
	err := db.WithContext(ctx).Model(&entity.FlashSaleVariant{}).
		Where(column.VariantID.In(ids)).
		Where(column.FlashSaleID.InSubquery(sameTime)).
		Distinct().Pluck(column.VariantID.Str(), variantIDs).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*FlashSaleRepositoryImpl).FindOverlapping")
	}
	return nil
}

// belowRegularPrice keeps only promotions that are cheaper than the variant.
// The reason this is checked on every read is because a seller can lower the regular price after the sale was created.
func belowRegularPrice() string {
	return table.FlashSaleVariant + "." + column.FlashPrice.Str() + " < (SELECT " + table.ProductVariant + "." + column.Price.Str() +
		" FROM " + table.ProductVariant + " WHERE " + table.ProductVariant + "." + column.ID.Str() + " = " + table.FlashSaleVariant + "." + column.VariantID.Str() + ")"
}

// productsOnSale selects the products with a variant that has a flash price now.
func productsOnSale(db *gorm.DB, now time.Time) *gorm.DB {
	running := db.Model(&entity.FlashSale{}).Select(column.ID.Str()).
		Where(column.StartsAt.Lt(now)).
		Where(column.EndsAt.Gt(now))
	variants := db.Model(&entity.FlashSaleVariant{}).Select(column.VariantID.Str()).
		Where(column.FlashSaleID.InSubquery(running)).
		Where(column.FlashUsed.Str() + " < " + column.FlashStock.Str()).
		Where(belowRegularPrice())
	return db.Model(&entity.ProductVariant{}).Select(column.ProductID.Str()).
		Where(column.ID.InSubquery(variants))
}
