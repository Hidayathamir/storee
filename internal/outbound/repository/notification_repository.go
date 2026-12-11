package repository

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/constant/column"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/pagination"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

//go:generate moq -out=../../mock/MockRepositoryNotification.go -pkg=mock . NotificationRepository

type NotificationRepository interface {
	Create(ctx context.Context, db *gorm.DB, notification *entity.Notification) error
	FindPageByUserID(ctx context.Context, db *gorm.DB, notificationList *entity.NotificationList, userID int64, cursor pagination.Cursor, hasCursor bool, limit int) error
	CountUnreadByUserID(ctx context.Context, db *gorm.DB, userID int64) (int64, error)
	MarkRead(ctx context.Context, db *gorm.DB, notification *entity.Notification, userID int64) error
	MarkAllRead(ctx context.Context, db *gorm.DB, userID int64) (int64, error)
}

var _ NotificationRepository = &NotificationRepositoryImpl{}

type NotificationRepositoryImpl struct {
	Cfg *config.Config
}

func NewNotificationRepository(cfg *config.Config) *NotificationRepositoryImpl {
	return &NotificationRepositoryImpl{
		Cfg: cfg,
	}
}

// The reason Create uses ON CONFLICT DO NOTHING is because a redelivered order status event must not insert a second row, so the unique triple absorbs the duplicate instead of surfacing a conflict.
func (r *NotificationRepositoryImpl) Create(ctx context.Context, db *gorm.DB, notification *entity.Notification) error {
	result := db.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(notification)
	if result.Error != nil {
		if isForeignKeyViolation(result.Error) {
			err := errkit.SetCode(result.Error, http.StatusNotFound)
			return errkit.AddFuncName(err, "repository.(*NotificationRepositoryImpl).Create")
		}
		return errkit.AddFuncName(result.Error, "repository.(*NotificationRepositoryImpl).Create")
	}
	if result.RowsAffected == 0 {
		existing := entity.Notification{}
		if err := r.FindByUserOrderAndType(ctx, db, &existing, notification.UserID, notification.OrderID, notification.Type); err != nil {
			return errkit.AddFuncName(err, "repository.(*NotificationRepositoryImpl).Create")
		}
		*notification = existing
	}
	return nil
}

func (r *NotificationRepositoryImpl) FindByUserOrderAndType(ctx context.Context, db *gorm.DB, notification *entity.Notification, userID int64, orderID int64, notificationType string) error {
	err := db.WithContext(ctx).
		Where(column.UserID.Eq(userID)).
		Where(column.OrderID.Eq(orderID)).
		Where(column.Type.Eq(notificationType)).
		Take(notification).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = errkit.SetCode(err, http.StatusNotFound)
		}
		return errkit.AddFuncName(err, "repository.(*NotificationRepositoryImpl).FindByUserOrderAndType")
	}
	return nil
}

func (r *NotificationRepositoryImpl) FindPageByUserID(ctx context.Context, db *gorm.DB, notificationList *entity.NotificationList, userID int64, cursor pagination.Cursor, hasCursor bool, limit int) error {
	query := db.WithContext(ctx).Model(&entity.Notification{}).
		Where(column.UserID.Eq(userID)).
		Order(column.CreatedAt.Desc()).
		Order(column.ID.Desc()).
		Limit(limit)
	if hasCursor {
		q, cAt, cID := column.KeysetBefore(cursor.CreatedAt, cursor.ID)
		query = query.Where(q, cAt, cID)
	}
	err := query.Find(notificationList).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*NotificationRepositoryImpl).FindPageByUserID")
	}
	return nil
}

func (r *NotificationRepositoryImpl) CountUnreadByUserID(ctx context.Context, db *gorm.DB, userID int64) (int64, error) {
	var count int64
	err := db.WithContext(ctx).Model(&entity.Notification{}).
		Where(column.UserID.Eq(userID)).
		Where(column.ReadAt.IsNull()).
		Count(&count).Error
	if err != nil {
		return 0, errkit.AddFuncName(err, "repository.(*NotificationRepositoryImpl).CountUnreadByUserID")
	}
	return count, nil
}

// The reason MarkRead scopes the update to the owner and the unread state is because another user's row must read as missing and a repeated mark must stay a no-op, so the guard serves both rules in one statement.
func (r *NotificationRepositoryImpl) MarkRead(ctx context.Context, db *gorm.DB, notification *entity.Notification, userID int64) error {
	now := time.Now()
	res := db.WithContext(ctx).Model(&entity.Notification{}).
		Where(column.ID.Eq(notification.ID)).
		Where(column.UserID.Eq(userID)).
		Where(column.ReadAt.IsNull()).
		Update(column.ReadAt.Str(), now)
	if res.Error != nil {
		return errkit.AddFuncName(res.Error, "repository.(*NotificationRepositoryImpl).MarkRead")
	}
	if res.RowsAffected == 1 {
		notification.ReadAt = &now
		return nil
	}
	existing := entity.Notification{}
	err := db.WithContext(ctx).
		Where(column.ID.Eq(notification.ID)).
		Where(column.UserID.Eq(userID)).
		Take(&existing).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = errkit.SetCode(err, http.StatusNotFound)
		}
		return errkit.AddFuncName(err, "repository.(*NotificationRepositoryImpl).MarkRead")
	}
	*notification = existing
	return nil
}

func (r *NotificationRepositoryImpl) MarkAllRead(ctx context.Context, db *gorm.DB, userID int64) (int64, error) {
	res := db.WithContext(ctx).Model(&entity.Notification{}).
		Where(column.UserID.Eq(userID)).
		Where(column.ReadAt.IsNull()).
		Update(column.ReadAt.Str(), gorm.Expr("now()"))
	if res.Error != nil {
		return 0, errkit.AddFuncName(res.Error, "repository.(*NotificationRepositoryImpl).MarkAllRead")
	}
	return res.RowsAffected, nil
}
