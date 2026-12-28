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
	images := repository.NewImageRepositoryMwLogger(repository.NewImageRepository(nil))
	for name, lookup := range map[string]func(*gorm.DB) error{
		"image": func(db *gorm.DB) error { return images.FindByID(ctx, db, &entity.Image{}, 1) },
		"user":  func(db *gorm.DB) error { return users.FindByID(ctx, db, &entity.User{}, 1) },
		"name":  func(db *gorm.DB) error { return users.FindByUsername(ctx, db, &entity.User{}, "fixture") },
		"token": func(db *gorm.DB) error { return users.FindByVerificationToken(ctx, db, &entity.User{}, "fixture") },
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
