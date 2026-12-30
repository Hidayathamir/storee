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

func (r *ReturnPhotoRepositoryImpl) Create(ctx context.Context, db *gorm.DB, photo *entity.OrderReturnPhoto) error {
	if err := db.WithContext(ctx).Create(photo).Error; err != nil {
		return errkit.AddFuncName(err, "repository.(*ReturnPhotoRepositoryImpl).Create")
	}
	return nil
}

func (r *ReturnPhotoRepositoryImpl) CountByOrderID(ctx context.Context, db *gorm.DB, orderID int64) (int64, error) {
	var count int64
	err := db.WithContext(ctx).Model(&entity.OrderReturnPhoto{}).Where(column.OrderID.Eq(orderID)).Count(&count).Error
	if err != nil {
		return 0, errkit.AddFuncName(err, "repository.(*ReturnPhotoRepositoryImpl).CountByOrderID")
	}
	return count, nil
}

func (r *ReturnPhotoRepositoryImpl) FindByIDAndOrderID(ctx context.Context, db *gorm.DB, photo *entity.OrderReturnPhoto, id int64, orderID int64) error {
	err := db.WithContext(ctx).Where(column.ID.Eq(id)).Where(column.OrderID.Eq(orderID)).Take(photo).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = errkit.SetMessage(errkit.SetCode(err, http.StatusNotFound), "photo not found")
		}
		return errkit.AddFuncName(err, "repository.(*ReturnPhotoRepositoryImpl).FindByIDAndOrderID")
	}
	return nil
}
