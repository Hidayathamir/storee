package repository

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/constant/column"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"gorm.io/gorm"
)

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
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = errkit.SetCode(err, http.StatusNotFound)
		}
		return errkit.AddFuncName(err, "repository.(*PaymentRepositoryImpl).FindByIDForUpdate")
	}
	return nil
}

func (r *PaymentRepositoryImpl) FindPendingByCheckoutID(ctx context.Context, db *gorm.DB, payment *entity.Payment, checkoutID int64) error {
	err := db.WithContext(ctx).
		Where(column.CheckoutID.Eq(checkoutID)).
		Where(column.Status.Eq(entity.PaymentStatusPending)).
		Take(payment).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = errkit.SetCode(err, http.StatusNotFound)
		}
		return errkit.AddFuncName(err, "repository.(*PaymentRepositoryImpl).FindPendingByCheckoutID")
	}
	return nil
}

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

// MarkRefunded records money that came too late and went back to the buyer.
func (r *PaymentRepositoryImpl) MarkRefunded(ctx context.Context, db *gorm.DB, payment *entity.Payment) error {
	updates := map[string]any{column.Status.Str(): entity.PaymentStatusRefunded}
	res := db.WithContext(ctx).Model(&entity.Payment{}).
		Where(column.ID.Eq(payment.ID)).
		Where(column.Status.Eq(entity.PaymentStatusPending)).
		Updates(updates)
	if res.Error != nil {
		return errkit.AddFuncName(res.Error, "repository.(*PaymentRepositoryImpl).MarkRefunded")
	}
	if res.RowsAffected != 1 {
		err := errkit.SetMessage(errkit.SetCode(errors.New("payment changed"), http.StatusConflict), "payment changed")
		return errkit.AddFuncName(err, "repository.(*PaymentRepositoryImpl).MarkRefunded")
	}
	payment.Status = entity.PaymentStatusRefunded
	return nil
}
