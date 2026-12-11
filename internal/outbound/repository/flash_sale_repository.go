package repository

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/constant/column"
	"github.com/Hidayathamir/storee/pkg/constant/table"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/pagination"
	"gorm.io/gorm"
)

//go:generate moq -out=../../mock/MockRepositoryFlashSale.go -pkg=mock . FlashSaleRepository

type FlashSaleRepository interface {
	Create(ctx context.Context, db *gorm.DB, sale *entity.FlashSale) error
	Update(ctx context.Context, db *gorm.DB, sale *entity.FlashSale) error
	Delete(ctx context.Context, db *gorm.DB, sale *entity.FlashSale) error
	FindByID(ctx context.Context, db *gorm.DB, sale *entity.FlashSale, id int64) error
	FindByIDForUpdate(ctx context.Context, db *gorm.DB, sale *entity.FlashSale, id int64) error
	FindPage(ctx context.Context, db *gorm.DB, saleList *entity.FlashSaleList, cursor pagination.Cursor, hasCursor bool, limit int) error
	RedeemFlash(ctx context.Context, db *gorm.DB, linkID int64, quantity int64) error
	AttachActiveForVariants(ctx context.Context, db *gorm.DB, variantList *entity.ProductVariantList, now time.Time) error
	AttachActiveForVariantsForUpdate(ctx context.Context, db *gorm.DB, variantList *entity.ProductVariantList, now time.Time) error
	FindActiveByVariantIDForUpdate(ctx context.Context, db *gorm.DB, variant *entity.ProductVariant, variantID int64, now time.Time) error
}

var _ FlashSaleRepository = &FlashSaleRepositoryImpl{}

type FlashSaleRepositoryImpl struct {
	Cfg *config.Config
}

func NewFlashSaleRepository(cfg *config.Config) *FlashSaleRepositoryImpl {
	return &FlashSaleRepositoryImpl{
		Cfg: cfg,
	}
}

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
		err = errkit.SetCode(err, http.StatusNotFound)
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
		err = errkit.SetCode(err, http.StatusNotFound)
		return errkit.AddFuncName(err, "repository.(*FlashSaleRepositoryImpl).FindByIDForUpdate")
	}
	return nil
}

func (r *FlashSaleRepositoryImpl) FindPage(ctx context.Context, db *gorm.DB, saleList *entity.FlashSaleList, cursor pagination.Cursor, hasCursor bool, limit int) error {
	query := db.WithContext(ctx).Table(table.FlashSale).
		Preload("Variants", func(db *gorm.DB) *gorm.DB {
			return db.Order(column.ID.Str())
		}).
		Order(column.CreatedAt.Desc()).
		Order(column.ID.Desc()).
		Limit(limit)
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

// The reason RedeemFlash is a guarded UPDATE on the link row is because the
// promo pool is shared stock, so two checkouts must not both spend the last
// promo unit; the remaining-stock predicate keeps the increment atomic.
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
	// The reason the join selects explicit table-qualified columns is because
	// the promo display must ride one grouped query for the whole batch, and
	// unqualified names would collide between the two joined tables.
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
		}
	}
	return nil
}

// The reason the single-variant read joins both tables under FOR UPDATE is because checkout must lock the promo counters beside the variant row, so the split it prices cannot drift before the guarded redeem.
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
