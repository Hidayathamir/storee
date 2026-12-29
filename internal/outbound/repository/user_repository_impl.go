package repository

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/constant/column"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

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
	if len(user.UpdateFields) == 0 {
		return nil
	}
	query := db.WithContext(ctx).Model(&entity.User{}).Where(column.ID.Eq(user.ID))
	if user.ExpectedVerificationToken != nil {
		query = query.Where(column.VerificationToken.Eq(*user.ExpectedVerificationToken))
	}
	if user.ExpectedTokenVersion != nil {
		query = query.Where(column.TokenVersion.Eq(*user.ExpectedTokenVersion))
	}
	result := query.Select(user.UpdateFields).Updates(user)
	if result.Error != nil {
		return errkit.AddFuncName(result.Error, "repository.(*UserRepositoryImpl).Update")
	}
	if result.RowsAffected == 0 {
		err := errkit.SetCode(errors.New("user was modified concurrently"), http.StatusConflict)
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
	err := db.WithContext(ctx).Model(&entity.User{}).Where("LOWER("+column.Username.Str()+") = ?", strings.ToLower(username)).Count(&total).Error
	if err != nil {
		return 0, errkit.AddFuncName(err, "repository.(*UserRepositoryImpl).CountByUsername")
	}
	return total, nil
}

func (r *UserRepositoryImpl) FindByID(ctx context.Context, db *gorm.DB, user *entity.User, id int64) error {
	err := db.WithContext(ctx).Where(column.ID.Eq(id)).Take(user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = errkit.SetCode(err, http.StatusNotFound)
		}
		return errkit.AddFuncName(err, "repository.(*UserRepositoryImpl).FindByID")
	}
	return nil
}

func (r *UserRepositoryImpl) FindByUsername(ctx context.Context, db *gorm.DB, user *entity.User, username string) error {
	err := db.WithContext(ctx).Where("LOWER("+column.Username.Str()+") = ?", strings.ToLower(username)).Take(user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = errkit.SetCode(err, http.StatusNotFound)
		}
		return errkit.AddFuncName(err, "repository.(*UserRepositoryImpl).FindByUsername")
	}
	return nil
}

// FindByEmailForUpdate ignores upper and lower case. An exact match wins, because old
// accounts can have emails that differ only in case.
func (r *UserRepositoryImpl) FindByEmailForUpdate(ctx context.Context, db *gorm.DB, user *entity.User, email string) error {
	err := db.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("lower("+column.Email.Str()+") = lower(?)", email).
		Order(clause.OrderBy{Expression: clause.Expr{SQL: column.Email.Str() + " = ? desc", Vars: []any{email}}}).
		Take(user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = errkit.SetCode(err, http.StatusNotFound)
		}
		return errkit.AddFuncName(err, "repository.(*UserRepositoryImpl).FindByEmailForUpdate")
	}
	return nil
}

func (r *UserRepositoryImpl) FindByVerificationToken(ctx context.Context, db *gorm.DB, user *entity.User, token string) error {
	err := db.WithContext(ctx).Where(column.VerificationToken.Eq(token)).Take(user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = errkit.SetCode(err, http.StatusNotFound)
		}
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

// FindByIDForUpdate locks the user row against other changes.
func (r *UserRepositoryImpl) FindByIDForUpdate(ctx context.Context, db *gorm.DB, user *entity.User, id int64) error {
	// The reason the lock is NO KEY UPDATE is because orders and products that refer to the user must not wait for it.
	err := db.WithContext(ctx).Clauses(clause.Locking{Strength: "NO KEY UPDATE"}).Where(column.ID.Eq(id)).Take(user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = errkit.SetCode(err, http.StatusNotFound)
		}
		return errkit.AddFuncName(err, "repository.(*UserRepositoryImpl).FindByIDForUpdate")
	}
	return nil
}

// FindBanned lists banned users by descending id, below beforeID when it is set.
func (r *UserRepositoryImpl) FindBanned(ctx context.Context, db *gorm.DB, userList *entity.UserList, beforeID int64, limit int) error {
	query := db.WithContext(ctx).Not(column.BannedAt.IsNull())
	if beforeID > 0 {
		query = query.Where(column.ID.Lt(beforeID))
	}
	err := query.Order(column.ID.Desc()).Limit(limit).Find(userList).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*UserRepositoryImpl).FindBanned")
	}
	return nil
}

// FindShopStats counts the active products, the followers and the reviews of a shop.
func (r *UserRepositoryImpl) FindShopStats(ctx context.Context, db *gorm.DB, stats *entity.ShopStats, sellerID int64) error {
	const q = `
select
    (select count(*) from products where seller_id = @seller and status = 'active' and deleted_at is null) as product_count,
    (select count(*) from seller_follows where following_id = @seller) as follower_count,
    count(r.id) as review_count,
    coalesce(avg(r.rating), 0) as average_rating
from product_reviews r
join products p on p.id = r.product_id
where p.seller_id = @seller and p.deleted_at is null`
	err := db.WithContext(ctx).Raw(q, map[string]any{"seller": sellerID}).Scan(stats).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*UserRepositoryImpl).FindShopStats")
	}
	return nil
}
