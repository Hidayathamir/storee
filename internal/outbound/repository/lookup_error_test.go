package repository_test

import (
	"context"
	"errors"
	"net/http"
	"syscall"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/internal/outbound/repository"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestLookupFailureClassification(t *testing.T) {
	ctx := context.Background()
	users := repository.NewUserRepositoryMwLogger(repository.NewUserRepository(nil))
	orders := repository.NewOrderRepositoryMwLogger(repository.NewOrderRepository(nil))
	payments := repository.NewPaymentRepositoryMwLogger(repository.NewPaymentRepository(nil))
	vouchers := repository.NewVoucherRepositoryMwLogger(repository.NewVoucherRepository(nil))
	categories := repository.NewCategoryRepositoryMwLogger(repository.NewCategoryRepository(nil))
	addresses := repository.NewAddressRepositoryMwLogger(repository.NewAddressRepository(nil))
	for name, lookup := range map[string]func(*gorm.DB) error{
		"order":    func(db *gorm.DB) error { return orders.FindByIDForUpdate(ctx, db, &entity.Order{}, 1) },
		"payment":  func(db *gorm.DB) error { return payments.FindByIDForUpdate(ctx, db, &entity.Payment{}, 1) },
		"voucher":  func(db *gorm.DB) error { return vouchers.FindByCodeForUpdate(ctx, db, &entity.Voucher{}, "fixture") },
		"category": func(db *gorm.DB) error { return categories.FindByID(ctx, db, &entity.Category{}, 1) },
		"address":  func(db *gorm.DB) error { return addresses.FindByID(ctx, db, &entity.Address{}, 1, 1) },
		"user":     func(db *gorm.DB) error { return users.FindByID(ctx, db, &entity.User{}, 1) },
		"name":     func(db *gorm.DB) error { return users.FindByUsername(ctx, db, &entity.User{}, "fixture") },
		"token":    func(db *gorm.DB) error { return users.FindByVerificationToken(ctx, db, &entity.User{}, "fixture") },
	} {
		t.Run(name, func(t *testing.T) {
			db, mock := newFakeDB(t)
			pool, err := db.DB()
			require.NoError(t, err)
			defer pool.Close()
			mock.ExpectQuery("SELECT").WillReturnRows(sqlmock.NewRows([]string{"id"}))
			err = lookup(db)
			require.Error(t, err)
			require.Equal(t, http.StatusNotFound, errkit.GetHTTPError(err).HTTPCode)

			mock.ExpectQuery("SELECT").WillReturnError(errors.New("syntax error near private_driver_text"))
			err = lookup(db)
			require.Error(t, err)
			require.Equal(t, http.StatusInternalServerError, errkit.GetHTTPError(err).HTTPCode)
			require.NotContains(t, errkit.GetHTTPError(err).Message, "private_driver_text")

			mock.ExpectQuery("SELECT").WillReturnError(syscall.ECONNRESET)
			mock.ExpectQuery("SELECT").WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))
			require.NoError(t, lookup(db))
			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}
