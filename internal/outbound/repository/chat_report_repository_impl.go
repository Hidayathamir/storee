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
// the same user.
func (r *ChatReportRepositoryImpl) Create(ctx context.Context, db *gorm.DB, report *entity.ChatReport) error {
	result := db.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(report)
	if result.Error != nil {
		return errkit.AddFuncName(result.Error, "repository.(*ChatReportRepositoryImpl).Create")
	}
	if result.RowsAffected == 0 {
		err := errkit.SetMessage(errkit.SetCode(errors.New("open report exists"), http.StatusConflict), "you reported this user already")
		return errkit.AddFuncName(err, "repository.(*ChatReportRepositoryImpl).Create")
	}
	return nil
}

// visibleTo leaves out the reports of chats that the admin is a part of.
func visibleTo(db *gorm.DB, adminID int64) *gorm.DB {
	return db.Not(column.ReporterID.Eq(adminID)).Not(column.ReportedID.Eq(adminID))
}

func (r *ChatReportRepositoryImpl) FindByID(ctx context.Context, db *gorm.DB, report *entity.ChatReport, id int64, adminID int64) error {
	err := visibleTo(db.WithContext(ctx), adminID).Where(column.ID.Eq(id)).Take(report).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = errkit.SetCode(err, http.StatusNotFound)
		}
		return errkit.AddFuncName(err, "repository.(*ChatReportRepositoryImpl).FindByID")
	}
	return nil
}

func (r *ChatReportRepositoryImpl) FindPage(ctx context.Context, db *gorm.DB, reportList *entity.ChatReportList, adminID int64, resolved bool, beforeID int64, limit int) error {
	query := visibleTo(db.WithContext(ctx), adminID)
	if resolved {
		query = query.Not(column.ResolvedAt.IsNull())
	} else {
		query = query.Where(column.ResolvedAt.IsNull())
	}
	if beforeID > 0 {
		query = query.Where(column.ID.Lt(beforeID))
	}
	err := query.Order(column.ID.Desc()).Limit(limit).Find(reportList).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*ChatReportRepositoryImpl).FindPage")
	}
	return nil
}

// Resolve closes an open report. A second call changes nothing.
func (r *ChatReportRepositoryImpl) Resolve(ctx context.Context, db *gorm.DB, id int64, adminID int64) error {
	err := visibleTo(db.WithContext(ctx), adminID).Model(&entity.ChatReport{}).
		Where(column.ID.Eq(id)).
		Where(column.ResolvedAt.IsNull()).
		Updates(map[string]any{column.ResolvedAt.Str(): gorm.Expr("now()"), column.ResolvedBy.Str(): adminID}).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*ChatReportRepositoryImpl).Resolve")
	}
	return nil
}
