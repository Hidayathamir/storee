package repository

import (
	"context"
	"errors"
	"net/http"

	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/constant/column"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// Create stores the report. It fails with 409 when the reporter has an open report about
// the same product.
func (r *ProductReportRepositoryImpl) Create(ctx context.Context, db *gorm.DB, report *entity.ProductReport) error {
	result := db.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(report)
	if result.Error != nil {
		return errkit.AddFuncName(result.Error, "repository.(*ProductReportRepositoryImpl).Create")
	}
	if result.RowsAffected == 0 {
		err := errkit.SetMessage(errkit.SetCode(errors.New("open report exists"), http.StatusConflict), "you reported this product already")
		return errkit.AddFuncName(err, "repository.(*ProductReportRepositoryImpl).Create")
	}
	return nil
}

func (r *ProductReportRepositoryImpl) FindPage(ctx context.Context, db *gorm.DB, reportList *entity.ProductReportList, resolved bool, beforeID int64, limit int) error {
	query := db.WithContext(ctx)
	if resolved {
		query = query.Not(column.ResolvedAt.IsNull())
	} else {
		query = query.Where(column.ResolvedAt.IsNull())
	}
	if beforeID > 0 {
		query = query.Where(column.ID.Lt(beforeID))
	}
	// The reason deleted products are loaded too is because the admin must see what the report was about.
	unscoped := func(db *gorm.DB) *gorm.DB { return db.Unscoped() }
	inOrder := func(db *gorm.DB) *gorm.DB { return db.Order(column.Position.Str()).Order(column.ID.Str()) }
	err := query.Preload("Product", unscoped).Preload("Product.Images", inOrder).Preload("Product.Seller").Preload("Reporter").
		Order(column.ID.Desc()).Limit(limit).Find(reportList).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*ProductReportRepositoryImpl).FindPage")
	}
	return nil
}

// Resolve closes one report. A second call changes nothing.
func (r *ProductReportRepositoryImpl) Resolve(ctx context.Context, db *gorm.DB, id int64, adminID int64) error {
	q, arg := column.ID.Eq(id)
	if err := closeReports(db.WithContext(ctx).Where(q, arg), adminID); err != nil {
		return errkit.AddFuncName(err, "repository.(*ProductReportRepositoryImpl).Resolve")
	}
	return nil
}

// ResolveOfProduct closes all open reports about one product.
func (r *ProductReportRepositoryImpl) ResolveOfProduct(ctx context.Context, db *gorm.DB, productID int64, adminID int64) error {
	q, arg := column.ProductID.Eq(productID)
	if err := closeReports(db.WithContext(ctx).Where(q, arg), adminID); err != nil {
		return errkit.AddFuncName(err, "repository.(*ProductReportRepositoryImpl).ResolveOfProduct")
	}
	return nil
}

func closeReports(query *gorm.DB, adminID int64) error {
	return query.Model(&entity.ProductReport{}).Where(column.ResolvedAt.IsNull()).
		Updates(map[string]any{column.ResolvedAt.Str(): gorm.Expr("now()"), column.ResolvedBy.Str(): adminID}).Error
}
