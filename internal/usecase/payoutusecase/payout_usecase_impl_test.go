package payoutusecase_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/internal/mock"
	"github.com/Hidayathamir/storee/internal/usecase/payoutusecase"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/pagination"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

const requestID = "5b7a1a52-6c0f-4a5e-9f0f-0d6a3f1f7c11"

// newUsecase has a shop with 50,000 held, 100,000 released and the given payouts.
func newUsecase(t *testing.T, payouts ...entity.Payout) (*payoutusecase.PayoutUsecaseImpl, *mock.PayoutRepositoryMock, sqlmock.Sqlmock) {
	t.Helper()
	conn, db, err := sqlmock.New()
	require.NoError(t, err)
	gormDB, err := gorm.Open(postgres.New(postgres.Config{Conn: conn, PreferSimpleProtocol: true}), &gorm.Config{})
	require.NoError(t, err)
	repo := &mock.PayoutRepositoryMock{
		CreateFunc: func(_ context.Context, _ *gorm.DB, payout *entity.Payout) error {
			payout.ID = 9
			payouts = append(payouts, *payout)
			return nil
		},
		FindByRequestIDFunc: func(_ context.Context, _ *gorm.DB, list *entity.PayoutList, sellerID int64, id string) error {
			for _, payout := range payouts {
				if payout.SellerID == sellerID && payout.RequestID == id {
					*list = append(*list, payout)
				}
			}
			return nil
		},
		FindPageBySellerIDFunc: func(_ context.Context, _ *gorm.DB, list *entity.PayoutList, _ int64, _ pagination.Cursor, _ bool, limit int) error {
			*list = append(*list, payouts[:min(limit, len(payouts))]...)
			return nil
		},
		SumBySellerIDFunc: func(context.Context, *gorm.DB, int64) (int64, error) {
			var sum int64
			for _, payout := range payouts {
				sum += payout.Amount
			}
			return sum, nil
		},
	}
	orders := &mock.OrderRepositoryMock{SumSellerAmountFunc: func(_ context.Context, _ *gorm.DB, _ int64, statuses []string) (int64, error) {
		if statuses[0] == entity.OrderStatusCompleted {
			return 100_000, nil
		}
		return 50_000, nil
	}}
	users := &mock.UserRepositoryMock{FindByIDForUpdateFunc: func(context.Context, *gorm.DB, *entity.User, int64) error { return nil }}
	return payoutusecase.NewPayoutUsecase(config.NewConfig(), gormDB, repo, orders, users), repo, db
}

func request(change func(*dto.CreatePayoutRequest)) dto.CreatePayoutRequest {
	req := dto.CreatePayoutRequest{SellerID: 7, RequestID: requestID, Amount: 60_000, BankName: " BCA ", AccountNumber: "0012345678", AccountName: "Shop Owner"}
	if change != nil {
		change(&req)
	}
	return req
}

func TestPayoutUsecaseImpl_Create(t *testing.T) {
	u, repo, db := newUsecase(t)
	db.ExpectBegin()
	db.ExpectCommit()
	res, err := u.Create(context.Background(), request(nil))
	require.NoError(t, err)
	require.Equal(t, dto.PayoutResponse{ID: 9, Amount: 60_000, BankName: "BCA", AccountEnding: "5678", AccountName: "Shop Owner"}, res)
	require.Equal(t, "0012345678", repo.CreateCalls()[0].Payout.AccountNumber)
	balance, err := u.Balance(context.Background(), 7)
	require.NoError(t, err)
	require.Equal(t, dto.SellerBalanceResponse{Held: 50_000, Released: 100_000, PaidOut: 60_000, Available: 40_000}, balance)

	db.ExpectBegin()
	db.ExpectCommit()
	again, err := u.Create(context.Background(), request(nil))
	require.NoError(t, err)
	require.Equal(t, res, again, "the same request gives the same payout")
	require.Len(t, repo.CreateCalls(), 1)

	db.ExpectBegin()
	db.ExpectRollback()
	_, err = u.Create(context.Background(), request(func(req *dto.CreatePayoutRequest) {
		req.RequestID, req.Amount = "0c2b2a86-9a5c-4c57-a3e9-6b7f0f0f2d10", 40_001
	}))
	require.Equal(t, http.StatusConflict, errkit.GetHTTPError(err).HTTPCode)
	require.Len(t, repo.CreateCalls(), 1)
	require.NoError(t, db.ExpectationsWereMet())
}

func TestPayoutUsecaseImpl_Create_SameAccount(t *testing.T) {
	u, repo, db := newUsecase(t)
	repo.FindByIDAndSellerIDFunc = func(_ context.Context, _ *gorm.DB, payout *entity.Payout, id int64, sellerID int64) error {
		require.Equal(t, []int64{3, 7}, []int64{id, sellerID})
		*payout = entity.Payout{ID: 3, BankName: "BNI", AccountNumber: "987654321", AccountName: "Owner"}
		return nil
	}
	db.ExpectBegin()
	db.ExpectCommit()
	res, err := u.Create(context.Background(), dto.CreatePayoutRequest{SellerID: 7, RequestID: requestID, Amount: 60_000, FromPayoutID: 3})
	require.NoError(t, err)
	require.Equal(t, "987654321", repo.CreateCalls()[0].Payout.AccountNumber)
	require.Equal(t, []string{"BNI", "4321", "Owner"}, []string{res.BankName, res.AccountEnding, res.AccountName})
}

func TestPayoutUsecaseImpl_Create_Invalid(t *testing.T) {
	for name, change := range map[string]func(*dto.CreatePayoutRequest){
		"too small":        func(req *dto.CreatePayoutRequest) { req.Amount = 9_999 },
		"no request id":    func(req *dto.CreatePayoutRequest) { req.RequestID = "again" },
		"no bank":          func(req *dto.CreatePayoutRequest) { req.BankName = "  " },
		"account letters":  func(req *dto.CreatePayoutRequest) { req.AccountNumber = "12345a" },
		"account negative": func(req *dto.CreatePayoutRequest) { req.AccountNumber = "-12345" },
		"no name":          func(req *dto.CreatePayoutRequest) { req.AccountName = "" },
	} {
		t.Run(name, func(t *testing.T) {
			u, repo, _ := newUsecase(t)
			_, err := u.Create(context.Background(), request(change))
			require.Equal(t, http.StatusBadRequest, errkit.GetHTTPError(err).HTTPCode)
			require.Empty(t, repo.CreateCalls())
		})
	}
}

func TestPayoutUsecaseImpl_List(t *testing.T) {
	now := time.Now()
	u, _, _ := newUsecase(t, entity.Payout{ID: 3, AccountNumber: "0012345678", CreatedAt: now}, entity.Payout{ID: 2, CreatedAt: now}, entity.Payout{ID: 1, CreatedAt: now})
	res, err := u.List(context.Background(), dto.ListPayoutsRequest{SellerID: 7, Limit: 2})
	require.NoError(t, err)
	require.Len(t, res.Items, 2)
	require.Equal(t, "5678", res.Items[0].AccountEnding)
	require.True(t, res.HasMore)
	cursor, _, err := pagination.Decode(res.NextCursor)
	require.NoError(t, err)
	require.Equal(t, int64(2), cursor.ID)
	_, err = u.List(context.Background(), dto.ListPayoutsRequest{SellerID: 7, Cursor: "bad"})
	require.Equal(t, http.StatusBadRequest, errkit.GetHTTPError(err).HTTPCode)
}
