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
	"gorm.io/gorm"
)

//go:generate moq -out=../../mock/MockRepositoryPayment.go -pkg=mock . PaymentRepository

// The reason there is no plain FindByID is because every payment read either locks the row for a state flip or looks up the pending payment by order, so an unlocked read would only serve stale snapshots.
type PaymentRepository interface {
	Create(ctx context.Context, db *gorm.DB, payment *entity.Payment) error
	FindByIDForUpdate(ctx context.Context, db *gorm.DB, payment *entity.Payment, id int64) error
	FindPendingByOrderID(ctx context.Context, db *gorm.DB, payment *entity.Payment, orderID int64) error
	MarkPaid(ctx context.Context, db *gorm.DB, payment *entity.Payment) error
	MarkFailed(ctx context.Context, db *gorm.DB, payment *entity.Payment) error
}

var _ PaymentRepository = &PaymentRepositoryImpl{}

type PaymentRepositoryImpl struct {
	Cfg *config.Config
}

func NewPaymentRepository(cfg *config.Config) *PaymentRepositoryImpl {
	return &PaymentRepositoryImpl{
		Cfg: cfg,
	}
}

func (r *PaymentRepositoryImpl) Create(ctx context.Context, db *gorm.DB, payment *entity.Payment) error {
	err := db.WithContext(ctx).Create(payment).Error
	if err != nil {
		if isForeignKeyViolation(err) {
			err = errkit.SetCode(err, http.StatusNotFound)
		}
		return errkit.AddFuncName(err, "repository.(*PaymentRepositoryImpl).Create")
	}
	return nil
}

func (r *PaymentRepositoryImpl) FindByIDForUpdate(ctx context.Context, db *gorm.DB, payment *entity.Payment, id int64) error {
	err := db.WithContext(ctx).Clauses(lockForUpdate()).
		Where(column.ID.Eq(id)).
		Take(payment).Error
	if err != nil {
		err = errkit.SetCode(err, http.StatusNotFound)
		return errkit.AddFuncName(err, "repository.(*PaymentRepositoryImpl).FindByIDForUpdate")
	}
	return nil
}

func (r *PaymentRepositoryImpl) FindPendingByOrderID(ctx context.Context, db *gorm.DB, payment *entity.Payment, orderID int64) error {
	err := db.WithContext(ctx).
		Where(column.OrderID.Eq(orderID)).
		Where(column.Status.Eq(entity.PaymentStatusPending)).
		Take(payment).Error
	if err != nil {
		err = errkit.SetCode(err, http.StatusNotFound)
		return errkit.AddFuncName(err, "repository.(*PaymentRepositoryImpl).FindPendingByOrderID")
	}
	return nil
}

// The reason MarkPaid and MarkFailed guard on the pending status is because a replayed confirm must never flip a terminal payment, so the guard turns a double flip into a conflict the caller can read and return.
func (r *PaymentRepositoryImpl) MarkPaid(ctx context.Context, db *gorm.DB, payment *entity.Payment) error {
	updates := map[string]any{
		column.Status.Str(): entity.PaymentStatusPaid,
		column.PaidAt.Str(): gorm.Expr("now()"),
	}
	res := db.WithContext(ctx).Model(&entity.Payment{}).
		Where(column.ID.Eq(payment.ID)).
		Where(column.Status.Eq(entity.PaymentStatusPending)).
		Updates(updates)
	if res.Error != nil {
		return errkit.AddFuncName(res.Error, "repository.(*PaymentRepositoryImpl).MarkPaid")
	}
	if res.RowsAffected != 1 {
		err := errkit.SetMessage(errkit.SetCode(errors.New("payment changed"), http.StatusConflict), "payment changed")
		return errkit.AddFuncName(err, "repository.(*PaymentRepositoryImpl).MarkPaid")
	}
	payment.Status = entity.PaymentStatusPaid
	paidAt := time.Now()
	payment.PaidAt = &paidAt
	return nil
}

func (r *PaymentRepositoryImpl) MarkFailed(ctx context.Context, db *gorm.DB, payment *entity.Payment) error {
	updates := map[string]any{column.Status.Str(): entity.PaymentStatusFailed}
	res := db.WithContext(ctx).Model(&entity.Payment{}).
		Where(column.ID.Eq(payment.ID)).
		Where(column.Status.Eq(entity.PaymentStatusPending)).
		Updates(updates)
	if res.Error != nil {
		return errkit.AddFuncName(res.Error, "repository.(*PaymentRepositoryImpl).MarkFailed")
	}
	if res.RowsAffected != 1 {
		err := errkit.SetMessage(errkit.SetCode(errors.New("payment changed"), http.StatusConflict), "payment changed")
		return errkit.AddFuncName(err, "repository.(*PaymentRepositoryImpl).MarkFailed")
	}
	payment.Status = entity.PaymentStatusFailed
	return nil
}
