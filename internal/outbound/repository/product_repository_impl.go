package repository

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/constant/column"
	"github.com/Hidayathamir/storee/pkg/constant/table"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/pagination"
	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func isForeignKeyViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23503"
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
	}).Preload("Variants.Options", func(db *gorm.DB) *gorm.DB {
		return db.Order(column.ID.Str())
	}).Where(column.ID.Eq(id)).Take(product).Error
	if err != nil {
		// The reason only ErrRecordNotFound is tagged 404 is because a DB failure must surface as 500, not a fake missing product.
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = errkit.SetMessage(errkit.SetCode(err, http.StatusNotFound), "product not found")
		}
		return errkit.AddFuncName(err, "repository.(*ProductRepositoryImpl).FindByID")
	}
	return nil
}

func lockForUpdate() clause.Locking {
	return clause.Locking{Strength: "UPDATE"}
}

func lockForUpdateOf(tables ...string) clause.Locking {
	return clause.Locking{Strength: "UPDATE", Table: clause.Table{Name: strings.Join(tables, ", ")}}
}

func (r *ProductRepositoryImpl) FindByIDForUpdate(ctx context.Context, db *gorm.DB, product *entity.Product, id int64) error {
	err := db.WithContext(ctx).Clauses(lockForUpdate()).Preload("Images", func(db *gorm.DB) *gorm.DB {
		return db.Order(column.Position.Str()).Order(column.ID.Str())
	}).Where(column.ID.Eq(id)).Take(product).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = errkit.SetMessage(errkit.SetCode(err, http.StatusNotFound), "product not found")
		}
		return errkit.AddFuncName(err, "repository.(*ProductRepositoryImpl).FindByIDForUpdate")
	}
	return nil
}

func (r *ProductRepositoryImpl) FindPage(ctx context.Context, db *gorm.DB, productList *entity.ProductList, categoryID *int64, sellerID *int64, status string, onSale bool, cursor pagination.Cursor, hasCursor bool, limit int) error {
	query := db.WithContext(ctx).Table(table.Product).
		Order(column.CreatedAt.Desc()).
		Order(column.ID.Desc()).
		Limit(limit)

	if categoryID != nil {
		q, arg := column.CategoryID.Eq(*categoryID)
		query = query.Where(q, arg)
	}
	if sellerID != nil {
		q, arg := column.SellerID.Eq(*sellerID)
		query = query.Where(q, arg)
	}
	if status != "" {
		q, arg := column.Status.Eq(status)
		query = query.Where(q, arg)
	}
	if onSale {
		query = query.Where(column.ID.InSubquery(productsOnSale(db, time.Now())))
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
		variantList := entity.ProductVariantList{}
		if err := db.WithContext(ctx).Where(q, arg).Find(&variantList).Error; err != nil {
			return errkit.AddFuncName(err, "repository.(*ProductRepositoryImpl).FindPage")
		}
		variantsByProduct := make(map[int64][]entity.ProductVariant)
		for _, variant := range variantList {
			variantsByProduct[variant.ProductID] = append(variantsByProduct[variant.ProductID], variant)
		}
		for i := range *productList {
			(*productList)[i].Variants = variantsByProduct[(*productList)[i].ID]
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

// DeleteImageByID removes one gallery row of productID. Zero rows affected
// means the image does not belong to that product.
func (r *ProductRepositoryImpl) DeleteImageByID(ctx context.Context, db *gorm.DB, imageID int64, productID int64) error {
	idQuery, idArg := column.ID.Eq(imageID)
	productQuery, productArg := column.ProductID.Eq(productID)
	res := db.WithContext(ctx).Where(idQuery, idArg).Where(productQuery, productArg).Delete(&entity.ProductImage{})
	if res.Error != nil {
		return errkit.AddFuncName(res.Error, "repository.(*ProductRepositoryImpl).DeleteImageByID")
	}
	if res.RowsAffected != 1 {
		err := errkit.SetMessage(errkit.SetCode(errors.New("product image not found"), http.StatusNotFound), "product image not found")
		return errkit.AddFuncName(err, "repository.(*ProductRepositoryImpl).DeleteImageByID")
	}
	return nil
}

// DeleteImageByURL removes the gallery rows of productID carrying imageURL.
// Zero rows affected means the URL does not belong to that product.
func (r *ProductRepositoryImpl) DeleteImageByURL(ctx context.Context, db *gorm.DB, imageURL string, productID int64) error {
	urlQuery, urlArg := column.ImageURL.Eq(imageURL)
	productQuery, productArg := column.ProductID.Eq(productID)
	res := db.WithContext(ctx).Where(urlQuery, urlArg).Where(productQuery, productArg).Delete(&entity.ProductImage{})
	if res.Error != nil {
		return errkit.AddFuncName(res.Error, "repository.(*ProductRepositoryImpl).DeleteImageByURL")
	}
	if res.RowsAffected == 0 {
		err := errkit.SetMessage(errkit.SetCode(errors.New("product image not found"), http.StatusNotFound), "product image not found")
		return errkit.AddFuncName(err, "repository.(*ProductRepositoryImpl).DeleteImageByURL")
	}
	return nil
}

// IsImageKeyUsed reports whether a product gallery or an order still shows the
// stored file. It matches the end of the URL, because one file has an internal
// and a public address. A wildcard inside key can only keep a file too long.
func (r *ProductRepositoryImpl) IsImageKeyUsed(ctx context.Context, db *gorm.DB, used *bool, key string) error {
	query, arg := column.ImageURL.Str()+" LIKE ?", "%/"+key
	gallery := db.Model(&entity.ProductImage{}).Select("1").Where(query, arg)
	orders := db.Unscoped().Model(&entity.OrderItem{}).Select("1").Where(query, arg)
	err := db.WithContext(ctx).Raw("SELECT EXISTS (?) OR EXISTS (?)", gallery, orders).Scan(used).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*ProductRepositoryImpl).IsImageKeyUsed")
	}
	return nil
}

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

func (r *ProductRepositoryImpl) AttachSellers(ctx context.Context, db *gorm.DB, productList *entity.ProductList) error {
	if len(*productList) == 0 {
		return nil
	}
	seen := make(map[int64]struct{})
	ids := make([]int64, 0, len(*productList))
	for _, p := range *productList {
		if p.SellerID == nil {
			continue
		}
		if _, ok := seen[*p.SellerID]; ok {
			continue
		}
		seen[*p.SellerID] = struct{}{}
		ids = append(ids, *p.SellerID)
	}
	if len(ids) == 0 {
		return nil
	}
	userList := entity.UserList{}
	q, arg := column.ID.In(ids)
	err := db.WithContext(ctx).Where(q, arg).Find(&userList).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*ProductRepositoryImpl).AttachSellers")
	}
	byID := make(map[int64]*entity.User, len(userList))
	for i := range userList {
		user := userList[i]
		byID[user.ID] = &user
	}
	for i := range *productList {
		if (*productList)[i].SellerID == nil {
			continue
		}
		if user, ok := byID[*(*productList)[i].SellerID]; ok {
			(*productList)[i].Seller = user
		}
	}
	return nil
}

func (r *ProductRepositoryImpl) CountBySellerID(ctx context.Context, db *gorm.DB, sellerID int64) (int64, error) {
	var total int64
	q, arg := column.SellerID.Eq(sellerID)
	err := db.WithContext(ctx).Model(&entity.Product{}).Where(q, arg).Count(&total).Error
	if err != nil {
		return 0, errkit.AddFuncName(err, "repository.(*ProductRepositoryImpl).CountBySellerID")
	}
	return total, nil
}

// ChangeStatusOfSeller moves all products of the seller from one status to another. It
// returns the ids of the changed products.
func (r *ProductRepositoryImpl) ChangeStatusOfSeller(ctx context.Context, db *gorm.DB, ids *[]int64, sellerID int64, from string, to string) error {
	// The reason the rows are locked in id order first is because a checkout locks products in the same order, so the two cannot deadlock.
	err := db.WithContext(ctx).Model(&entity.Product{}).Clauses(lockForUpdate()).
		Where(column.SellerID.Eq(sellerID)).
		Where(column.Status.Eq(from)).
		Order(column.ID.Str()).
		Pluck(column.ID.Str(), ids).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*ProductRepositoryImpl).ChangeStatusOfSeller")
	}
	if len(*ids) == 0 {
		return nil
	}
	err = db.WithContext(ctx).Model(&entity.Product{}).
		Where(column.SellerID.Eq(sellerID)).
		Where(column.Status.Eq(from)).
		Update(column.Status.Str(), to).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*ProductRepositoryImpl).ChangeStatusOfSeller")
	}
	return nil
}

// LockSeller reports whether the seller is banned. The answer stays true until the end
// of the transaction, because a ban or its end waits for the lock.
func (r *ProductRepositoryImpl) LockSeller(ctx context.Context, db *gorm.DB, banned *bool, sellerID int64) error {
	seller := entity.User{}
	err := db.WithContext(ctx).Unscoped().Clauses(clause.Locking{Strength: "SHARE"}).
		Select(column.ID.Str(), column.BannedAt.Str()).
		Where(column.ID.Eq(sellerID)).
		Take(&seller).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = errkit.SetCode(err, http.StatusNotFound)
		}
		return errkit.AddFuncName(err, "repository.(*ProductRepositoryImpl).LockSeller")
	}
	*banned = seller.BannedAt != nil
	return nil
}

func (r *ProductRepositoryImpl) AddSold(ctx context.Context, db *gorm.DB, productID int64, quantity int64) error {
	q, arg := column.ID.Eq(productID)
	// The reason deleted products count too is because an order can complete after the seller removed the product.
	err := db.WithContext(ctx).Unscoped().Table(table.Product).Where(q, arg).
		UpdateColumn(column.SoldCount.Str(), gorm.Expr(column.SoldCount.Str()+" + ?", quantity)).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*ProductRepositoryImpl).AddSold")
	}
	return nil
}

func (r *ProductRepositoryImpl) SetStatus(ctx context.Context, db *gorm.DB, productID int64, status string, removedReason string) error {
	q, arg := column.ID.Eq(productID)
	err := db.WithContext(ctx).Table(table.Product).Where(q, arg).Updates(map[string]any{
		column.Status.Str():        status,
		column.RemovedReason.Str(): removedReason,
		column.RemovedDraft.Str():  gorm.Expr("? and "+column.Status.Str()+" = ?", status == entity.ProductStatusRemoved, entity.ProductStatusDraft),
		column.UpdatedAt.Str():     gorm.Expr("now()"),
	}).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*ProductRepositoryImpl).SetStatus")
	}
	return nil
}
