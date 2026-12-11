package repository

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/constant/column"
	"github.com/Hidayathamir/storee/pkg/constant/table"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/pagination"
	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// The reason a raced category delete maps to 404 is because Postgres
// SQLSTATE 23503 means the referenced row no longer exists, which is the
// same outcome as the pre-check in the usecase.
func isForeignKeyViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23503"
}

//go:generate moq -out=../../mock/MockRepositoryProduct.go -pkg=mock . ProductRepository

type ProductRepository interface {
	Create(ctx context.Context, db *gorm.DB, product *entity.Product) error
	Update(ctx context.Context, db *gorm.DB, product *entity.Product) error
	Delete(ctx context.Context, db *gorm.DB, product *entity.Product) error
	FindByID(ctx context.Context, db *gorm.DB, product *entity.Product, id int64) error
	FindByIDForUpdate(ctx context.Context, db *gorm.DB, product *entity.Product, id int64) error
	FindPage(ctx context.Context, db *gorm.DB, productList *entity.ProductList, categoryID *int64, status string, cursor pagination.Cursor, hasCursor bool, limit int) error
	ReplaceImages(ctx context.Context, db *gorm.DB, productID int64, images []entity.ProductImage) error
	AttachMinPrices(ctx context.Context, db *gorm.DB, productList *entity.ProductList) error
	FindByIDs(ctx context.Context, db *gorm.DB, productList *entity.ProductList, ids []int64) error
}

var _ ProductRepository = &ProductRepositoryImpl{}

type ProductRepositoryImpl struct {
	Cfg *config.Config
}

func NewProductRepository(cfg *config.Config) *ProductRepositoryImpl {
	return &ProductRepositoryImpl{
		Cfg: cfg,
	}
}

func (r *ProductRepositoryImpl) Create(ctx context.Context, db *gorm.DB, product *entity.Product) error {
	err := db.WithContext(ctx).Omit("Images", "Variants").Create(product).Error
	if err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			err = errkit.SetCode(err, http.StatusConflict)
		}
		if isForeignKeyViolation(err) {
			err = errkit.SetCode(err, http.StatusNotFound)
		}
		return errkit.AddFuncName(err, "repository.(*ProductRepositoryImpl).Create")
	}
	return nil
}

func (r *ProductRepositoryImpl) Update(ctx context.Context, db *gorm.DB, product *entity.Product) error {
	err := db.WithContext(ctx).Omit("Images", "Variants").Save(product).Error
	if err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			err = errkit.SetCode(err, http.StatusConflict)
		}
		if isForeignKeyViolation(err) {
			err = errkit.SetCode(err, http.StatusNotFound)
		}
		return errkit.AddFuncName(err, "repository.(*ProductRepositoryImpl).Update")
	}
	return nil
}

func (r *ProductRepositoryImpl) Delete(ctx context.Context, db *gorm.DB, product *entity.Product) error {
	err := db.WithContext(ctx).Delete(product).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*ProductRepositoryImpl).Delete")
	}
	return nil
}

func (r *ProductRepositoryImpl) FindByID(ctx context.Context, db *gorm.DB, product *entity.Product, id int64) error {
	err := db.WithContext(ctx).Preload("Images", func(db *gorm.DB) *gorm.DB {
		return db.Order(column.Position.Str()).Order(column.ID.Str())
	}).Preload("Variants", func(db *gorm.DB) *gorm.DB {
		return db.Order(column.ID.Str())
	}).Where(column.ID.Eq(id)).Take(product).Error
	if err != nil {
		err = errkit.SetCode(err, http.StatusNotFound)
		return errkit.AddFuncName(err, "repository.(*ProductRepositoryImpl).FindByID")
	}
	return nil
}

// The reason this uses FOR UPDATE is because the update path reads the row
// inside the transaction that replaces its images, so two concurrent updates
// must not interleave the row write and the image replacement.
func lockForUpdate() clause.Locking {
	return clause.Locking{Strength: "UPDATE"}
}

// The reason the strength carries an OF clause is because a joined checkout read must lock only the promo link rows, so cart writers on the sale header are not blocked.
func lockForUpdateOf(tables ...string) clause.Locking {
	return clause.Locking{Strength: "UPDATE", Table: clause.Table{Name: strings.Join(tables, ", ")}}
}

func (r *ProductRepositoryImpl) FindByIDForUpdate(ctx context.Context, db *gorm.DB, product *entity.Product, id int64) error {
	err := db.WithContext(ctx).Clauses(lockForUpdate()).Where(column.ID.Eq(id)).Take(product).Error
	if err != nil {
		err = errkit.SetCode(err, http.StatusNotFound)
		return errkit.AddFuncName(err, "repository.(*ProductRepositoryImpl).FindByIDForUpdate")
	}
	return nil
}

func (r *ProductRepositoryImpl) FindPage(ctx context.Context, db *gorm.DB, productList *entity.ProductList, categoryID *int64, status string, cursor pagination.Cursor, hasCursor bool, limit int) error {
	query := db.WithContext(ctx).Table(table.Product).
		Order(column.CreatedAt.Desc()).
		Order(column.ID.Desc()).
		Limit(limit)

	if categoryID != nil {
		q, arg := column.CategoryID.Eq(*categoryID)
		query = query.Where(q, arg)
	}
	if status != "" {
		q, arg := column.Status.Eq(status)
		query = query.Where(q, arg)
	}
	if hasCursor {
		q, cAt, cID := column.KeysetBefore(cursor.CreatedAt, cursor.ID)
		query = query.Where(q, cAt, cID)
	}

	err := query.Find(productList).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*ProductRepositoryImpl).FindPage")
	}

	if len(*productList) > 0 {
		ids := make([]int64, 0, len(*productList))
		for _, p := range *productList {
			ids = append(ids, p.ID)
		}
		imageList := entity.ProductImageList{}
		q, arg := column.ProductID.In(ids)
		if err := db.WithContext(ctx).Where(q, arg).
			Order(column.Position.Str()).
			Order(column.ID.Str()).
			Find(&imageList).Error; err != nil {
			return errkit.AddFuncName(err, "repository.(*ProductRepositoryImpl).FindPage")
		}
		byProduct := make(map[int64][]entity.ProductImage)
		for _, img := range imageList {
			byProduct[img.ProductID] = append(byProduct[img.ProductID], img)
		}
		for i := range *productList {
			(*productList)[i].Images = byProduct[(*productList)[i].ID]
		}
	}
	if err := r.AttachMinPrices(ctx, db, productList); err != nil {
		return err
	}
	return nil
}

func (r *ProductRepositoryImpl) ReplaceImages(ctx context.Context, db *gorm.DB, productID int64, images []entity.ProductImage) error {
	q, arg := column.ProductID.Eq(productID)
	if err := db.WithContext(ctx).Where(q, arg).Delete(&entity.ProductImage{}).Error; err != nil {
		return errkit.AddFuncName(err, "repository.(*ProductRepositoryImpl).ReplaceImages")
	}
	if len(images) == 0 {
		return nil
	}
	for i := range images {
		images[i].ProductID = productID
	}
	if err := db.WithContext(ctx).Create(&images).Error; err != nil {
		return errkit.AddFuncName(err, "repository.(*ProductRepositoryImpl).ReplaceImages")
	}
	return nil
}

// The reason AttachMinPrices runs a second grouped query is because the page
// query must stay on the products table for cursor ordering, while the
// display price is one MIN aggregate per product.
func (r *ProductRepositoryImpl) AttachMinPrices(ctx context.Context, db *gorm.DB, productList *entity.ProductList) error {
	if len(*productList) == 0 {
		return nil
	}
	ids := make([]int64, 0, len(*productList))
	for _, p := range *productList {
		ids = append(ids, p.ID)
	}
	type minPriceRow struct {
		ProductID int64  `gorm:"column:product_id"`
		MinPrice  *int64 `gorm:"column:min_price"`
	}
	rows := []minPriceRow{}
	q, arg := column.ProductID.In(ids)
	err := db.WithContext(ctx).Model(&entity.ProductVariant{}).
		Select(column.ProductID.Str()+", MIN("+column.Price.Str()+") AS min_price").
		Where(q, arg).
		Group(column.ProductID.Str()).
		Scan(&rows).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*ProductRepositoryImpl).AttachMinPrices")
	}
	byProduct := make(map[int64]*int64, len(rows))
	for _, row := range rows {
		price := row.MinPrice
		byProduct[row.ProductID] = price
	}
	for i := range *productList {
		(*productList)[i].MinPrice = byProduct[(*productList)[i].ID]
	}
	return nil
}

// The reason FindByIDs preloads images and variants is because search
// hydration must return the same display shape as the product list and
// detail endpoints.
func (r *ProductRepositoryImpl) FindByIDs(ctx context.Context, db *gorm.DB, productList *entity.ProductList, ids []int64) error {
	if len(ids) == 0 {
		return nil
	}
	q, arg := column.ID.In(ids)
	err := db.WithContext(ctx).Preload("Images", func(db *gorm.DB) *gorm.DB {
		return db.Order(column.Position.Str()).Order(column.ID.Str())
	}).Preload("Variants", func(db *gorm.DB) *gorm.DB {
		return db.Order(column.ID.Str())
	}).Where(q, arg).Find(productList).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*ProductRepositoryImpl).FindByIDs")
	}
	if err := r.AttachMinPrices(ctx, db, productList); err != nil {
		return err
	}
	return nil
}
