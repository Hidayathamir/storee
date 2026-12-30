package returnphotousecase_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/internal/mock"
	"github.com/Hidayathamir/storee/internal/usecase/returnphotousecase"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var png = []byte("\x89PNG\r\n\x1a\n broken lamp")

// newUsecase has order 9 of buyer 1 at seller 7 in this status, with this many photos.
func newUsecase(t *testing.T, status string, photos int64) (*returnphotousecase.ReturnPhotoUsecaseImpl, *mock.ReturnPhotoRepositoryMock, *mock.ReturnStorageMock) {
	t.Helper()
	conn, sqlMock, err := sqlmock.New()
	require.NoError(t, err)
	sqlMock.MatchExpectationsInOrder(false)
	for range 2 {
		sqlMock.ExpectBegin()
		sqlMock.ExpectCommit()
		sqlMock.ExpectRollback()
	}
	gormDB, err := gorm.Open(postgres.New(postgres.Config{Conn: conn, PreferSimpleProtocol: true}), &gorm.Config{})
	require.NoError(t, err)
	find := func(_ context.Context, _ *gorm.DB, order *entity.Order, _ int64) error {
		*order = entity.Order{ID: 9, UserID: 1, SellerID: new(int64(7)), Status: status}
		return nil
	}
	repo := &mock.ReturnPhotoRepositoryMock{
		CreateFunc: func(_ context.Context, _ *gorm.DB, photo *entity.OrderReturnPhoto) error {
			photo.ID = 4
			return nil
		},
		CountByOrderIDFunc: func(context.Context, *gorm.DB, int64) (int64, error) { return photos, nil },
		FindByIDAndOrderIDFunc: func(_ context.Context, _ *gorm.DB, photo *entity.OrderReturnPhoto, _ int64, _ int64) error {
			photo.PhotoKey = "returns/9/photo"
			return nil
		},
	}
	store := &mock.ReturnStorageMock{
		UploadPhotoFunc:   func(context.Context, string, []byte) error { return nil },
		DownloadPhotoFunc: func(context.Context, string) ([]byte, error) { return png, nil },
	}
	orders := &mock.OrderRepositoryMock{FindByIDFunc: find, FindByIDForUpdateFunc: find}
	return returnphotousecase.NewReturnPhotoUsecase(config.NewConfig(), gormDB, repo, orders, store), repo, store
}

func TestReturnPhotoUsecaseImpl_Add(t *testing.T) {
	for _, tc := range []struct {
		name   string
		status string
		userID int64
		photos int64
		data   []byte
		code   int
	}{
		{"buyer", entity.OrderStatusReturnRequested, 1, 4, png, 0},
		{"disputed", entity.OrderStatusReturnDisputed, 1, 0, png, 0},
		{"seller", entity.OrderStatusReturnRequested, 7, 0, png, http.StatusNotFound},
		{"decided", entity.OrderStatusRefunded, 1, 0, png, http.StatusConflict},
		{"too many", entity.OrderStatusReturnRequested, 1, 5, png, http.StatusConflict},
		{"no photo", entity.OrderStatusReturnRequested, 1, 0, []byte("<script>"), http.StatusBadRequest},
		{"empty", entity.OrderStatusReturnRequested, 1, 0, nil, http.StatusBadRequest},
		{"too large", entity.OrderStatusReturnRequested, 1, 0, append(append([]byte{}, png...), make([]byte, 10<<20)...), http.StatusBadRequest},
	} {
		t.Run(tc.name, func(t *testing.T) {
			u, repo, store := newUsecase(t, tc.status, tc.photos)
			res, err := u.Add(context.Background(), dto.AddReturnPhotoRequest{OrderID: 9, UserID: tc.userID, Data: tc.data})
			if tc.code != 0 {
				require.Equal(t, tc.code, errkit.GetHTTPError(err).HTTPCode)
				require.Empty(t, repo.CreateCalls())
				require.Empty(t, store.UploadPhotoCalls())
				return
			}
			require.NoError(t, err)
			require.Equal(t, int64(4), res.ID)
			require.Equal(t, repo.CreateCalls()[0].Photo.PhotoKey, store.UploadPhotoCalls()[0].Key)
		})
	}
}

func TestReturnPhotoUsecaseImpl_Get(t *testing.T) {
	for name, tc := range map[string]struct {
		actor dto.Actor
		code  int
	}{
		"buyer":    {dto.Actor{UserID: 1}, 0},
		"seller":   {dto.Actor{UserID: 7}, 0},
		"admin":    {dto.Actor{UserID: 50, IsAdmin: true}, 0},
		"stranger": {dto.Actor{UserID: 8}, http.StatusNotFound},
	} {
		t.Run(name, func(t *testing.T) {
			u, _, store := newUsecase(t, entity.OrderStatusRefunded, 1)
			res, err := u.Get(context.Background(), dto.GetReturnPhotoRequest{Actor: tc.actor, OrderID: 9, ID: 4})
			if tc.code != 0 {
				require.Equal(t, tc.code, errkit.GetHTTPError(err).HTTPCode)
				require.Empty(t, store.DownloadPhotoCalls())
				return
			}
			require.NoError(t, err)
			require.Equal(t, dto.PhotoResponse{Data: png, ContentType: "image/png"}, res)
		})
	}
}
