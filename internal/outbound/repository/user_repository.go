package repository

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/constant/column"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"gorm.io/gorm"
)

//go:generate moq -out=../../mock/MockRepositoryUser.go -pkg=mock . UserRepository

type UserRepository interface {
	Create(ctx context.Context, db *gorm.DB, user *entity.User) error
	Update(ctx context.Context, db *gorm.DB, user *entity.User) error
	CountByUsername(ctx context.Context, db *gorm.DB, username string) (int64, error)
	FindByID(ctx context.Context, db *gorm.DB, user *entity.User, id int64) error
	FindByUsername(ctx context.Context, db *gorm.DB, user *entity.User, username string) error
	FindByVerificationToken(ctx context.Context, db *gorm.DB, user *entity.User, token string) error
	FindByIDs(ctx context.Context, db *gorm.DB, userList *entity.UserList, ids []int64) error
	FindByUsernames(ctx context.Context, db *gorm.DB, userList *entity.UserList, usernames []string) error
}

var _ UserRepository = &UserRepositoryImpl{}

type UserRepositoryImpl struct {
	Cfg *config.Config
}

func NewUserRepository(cfg *config.Config) *UserRepositoryImpl {
	return &UserRepositoryImpl{
		Cfg: cfg,
	}
}

func (r *UserRepositoryImpl) Create(ctx context.Context, db *gorm.DB, user *entity.User) error {
	err := db.WithContext(ctx).Create(user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			err = errkit.SetCode(err, http.StatusConflict)
		}
		return errkit.AddFuncName(err, "repository.(*UserRepositoryImpl).Create")
	}
	return nil
}

func (r *UserRepositoryImpl) Update(ctx context.Context, db *gorm.DB, user *entity.User) error {
	err := db.WithContext(ctx).Save(user).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*UserRepositoryImpl).Update")
	}
	return nil
}

func (r *UserRepositoryImpl) Delete(ctx context.Context, db *gorm.DB, user *entity.User) error {
	err := db.WithContext(ctx).Delete(user).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*UserRepositoryImpl).Delete")
	}
	return nil
}

func (r *UserRepositoryImpl) CountByUsername(ctx context.Context, db *gorm.DB, username string) (int64, error) {
	var total int64
	err := db.WithContext(ctx).Model(&entity.User{}).Where(column.Username.Eq(username)).Count(&total).Error
	if err != nil {
		return 0, errkit.AddFuncName(err, "repository.(*UserRepositoryImpl).CountByUsername")
	}
	return total, nil
}

func (r *UserRepositoryImpl) FindByID(ctx context.Context, db *gorm.DB, user *entity.User, id int64) error {
	err := db.WithContext(ctx).Where(column.ID.Eq(id)).Take(user).Error
	if err != nil {
		err = errkit.SetCode(err, http.StatusNotFound)
		return errkit.AddFuncName(err, "repository.(*UserRepositoryImpl).FindByID")
	}
	return nil
}

func (r *UserRepositoryImpl) FindByUsername(ctx context.Context, db *gorm.DB, user *entity.User, username string) error {
	err := db.WithContext(ctx).Where(column.Username.Eq(username)).Take(user).Error
	if err != nil {
		err = errkit.SetCode(err, http.StatusNotFound)
		return errkit.AddFuncName(err, "repository.(*UserRepositoryImpl).FindByUsername")
	}
	return nil
}

func (r *UserRepositoryImpl) FindByVerificationToken(ctx context.Context, db *gorm.DB, user *entity.User, token string) error {
	err := db.WithContext(ctx).Where(column.VerificationToken.Eq(token)).Take(user).Error
	if err != nil {
		err = errkit.SetCode(err, http.StatusNotFound)
		return errkit.AddFuncName(err, "repository.(*UserRepositoryImpl).FindByVerificationToken")
	}
	return nil
}

func (r *UserRepositoryImpl) FindByIDs(ctx context.Context, db *gorm.DB, userList *entity.UserList, ids []int64) error {
	whereIn, argsIn := column.ID.In(ids)
	err := db.WithContext(ctx).Where(whereIn, argsIn).Find(userList).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*UserRepositoryImpl).FindByIDs")
	}
	return nil
}

// FindByUsernames matches case-insensitively so an @Alice handle resolves to
// the row stored as "alice".
func (r *UserRepositoryImpl) FindByUsernames(ctx context.Context, db *gorm.DB, userList *entity.UserList, usernames []string) error {
	if len(usernames) == 0 {
		return nil
	}

	lowered := make([]string, 0, len(usernames))
	for _, username := range usernames {
		lowered = append(lowered, strings.ToLower(username))
	}

	whereIn := "LOWER(" + column.Username.Str() + ") IN ?"
	err := db.WithContext(ctx).Where(whereIn, lowered).Find(userList).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*UserRepositoryImpl).FindByUsernames")
	}
	return nil
}
