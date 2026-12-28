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

func (r *AddressRepositoryImpl) Create(ctx context.Context, db *gorm.DB, address *entity.Address) error {
	err := db.WithContext(ctx).Create(address).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*AddressRepositoryImpl).Create")
	}
	return nil
}

func (r *AddressRepositoryImpl) Update(ctx context.Context, db *gorm.DB, address *entity.Address) error {
	err := db.WithContext(ctx).Save(address).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*AddressRepositoryImpl).Update")
	}
	return nil
}

func (r *AddressRepositoryImpl) Delete(ctx context.Context, db *gorm.DB, address *entity.Address) error {
	err := db.WithContext(ctx).Delete(address).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*AddressRepositoryImpl).Delete")
	}
	return nil
}

func (r *AddressRepositoryImpl) FindByID(ctx context.Context, db *gorm.DB, address *entity.Address, id int64, userID int64) error {
	err := db.WithContext(ctx).Where(column.ID.Eq(id)).Where(column.UserID.Eq(userID)).Take(address).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = errkit.SetCode(err, http.StatusNotFound)
		}
		return errkit.AddFuncName(err, "repository.(*AddressRepositoryImpl).FindByID")
	}
	return nil
}

func (r *AddressRepositoryImpl) FindByUserID(ctx context.Context, db *gorm.DB, addressList *entity.AddressList, userID int64) error {
	err := db.WithContext(ctx).Model(&entity.Address{}).
		Where(column.UserID.Eq(userID)).
		Order(column.IsDefault.Desc()).
		Order(column.CreatedAt.Desc()).
		Order(column.ID.Desc()).
		Find(addressList).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*AddressRepositoryImpl).FindByUserID")
	}
	return nil
}

func (r *AddressRepositoryImpl) ClearDefault(ctx context.Context, db *gorm.DB, userID int64) error {
	// The reason the user row is locked is because two requests could otherwise both see no default address and both add one.
	err := db.WithContext(ctx).Clauses(lockForUpdate()).Select(column.ID.Str()).Where(column.ID.Eq(userID)).Take(&entity.User{}).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*AddressRepositoryImpl).ClearDefault")
	}

	updates := map[string]any{column.IsDefault.Str(): false}
	err = db.WithContext(ctx).Model(&entity.Address{}).
		Where(column.UserID.Eq(userID)).
		Where(column.IsDefault.Eq(true)).
		Updates(updates).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*AddressRepositoryImpl).ClearDefault")
	}
	return nil
}
