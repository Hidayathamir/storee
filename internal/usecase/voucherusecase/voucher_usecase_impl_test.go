package voucherusecase_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/pagination"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func validCreateVoucherRequest() dto.CreateVoucherRequest {
	return dto.CreateVoucherRequest{
		Actor:         dto.Actor{UserID: 1, IsAdmin: true},
		Code:          "SAVE10",
		DiscountType:  "amount",
		DiscountValue: 50000,
		MinSpend:      100000,
		UsageLimit:    100,
		ExpiresAt:     time.Now().Add(30 * 24 * time.Hour),
	}
}

func TestVoucherUsecaseImpl_Create_Success(t *testing.T) {
	f := newVoucherUsecase(t)

	f.Voucher.CreateFunc = func(ctx context.Context, db *gorm.DB, voucher *entity.Voucher) error {
		voucher.ID = 11
		require.Equal(t, "SAVE10", voucher.Code)
		require.Equal(t, "amount", voucher.DiscountType)
		require.Equal(t, int64(50000), voucher.DiscountValue)
		require.Equal(t, int64(100000), voucher.MinSpend)
		require.Equal(t, int64(100), voucher.UsageLimit)
		return nil
	}

	res, err := f.Usecase.Create(context.Background(), validCreateVoucherRequest())

	require.NoError(t, err)
	require.Equal(t, int64(11), res.ID)
	require.Equal(t, "SAVE10", res.Code)
	require.Equal(t, "amount", res.DiscountType)
	require.Equal(t, int64(50000), res.DiscountValue)
}

func TestVoucherUsecaseImpl_Create_Fail_PercentOver100(t *testing.T) {
	f := newVoucherUsecase(t)
	req := validCreateVoucherRequest()
	req.DiscountType = "percent"
	req.DiscountValue = 150

	_, err := f.Usecase.Create(context.Background(), req)

	require.Error(t, err)
	require.Equal(t, http.StatusBadRequest, errkit.GetHTTPError(err).HTTPCode)
}

func TestVoucherUsecaseImpl_Create_Fail_ZeroDiscount(t *testing.T) {
	f := newVoucherUsecase(t)
	req := validCreateVoucherRequest()
	req.DiscountValue = 0

	_, err := f.Usecase.Create(context.Background(), req)

	require.Error(t, err)
	require.Equal(t, http.StatusBadRequest, errkit.GetHTTPError(err).HTTPCode)
}

func TestVoucherUsecaseImpl_Create_Fail_DuplicateCode(t *testing.T) {
	f := newVoucherUsecase(t)
	f.Voucher.CreateFunc = func(ctx context.Context, db *gorm.DB, voucher *entity.Voucher) error {
		return errkit.SetCode(assert.AnError, http.StatusConflict)
	}

	_, err := f.Usecase.Create(context.Background(), validCreateVoucherRequest())

	require.Error(t, err)
	require.Equal(t, http.StatusConflict, errkit.GetHTTPError(err).HTTPCode)
}

func TestVoucherUsecaseImpl_Update_Success(t *testing.T) {
	f := newVoucherUsecase(t)
	f.DB.ExpectBegin()
	f.DB.ExpectCommit()
	f.Voucher.FindByIDForUpdateFunc = func(ctx context.Context, db *gorm.DB, voucher *entity.Voucher, id int64) error {
		voucher.ID = id
		voucher.Code = "SAVE10"
		voucher.UsedCount = 0
		return nil
	}
	f.Voucher.UpdateFunc = func(ctx context.Context, db *gorm.DB, voucher *entity.Voucher) error {
		require.Equal(t, int64(5), voucher.ID)
		require.Equal(t, "SAVE20", voucher.Code)
		require.Equal(t, int64(20000), voucher.DiscountValue)
		return nil
	}

	res, err := f.Usecase.Update(context.Background(), dto.UpdateVoucherRequest{
		Actor: dto.Actor{UserID: 1, IsAdmin: true},
		ID:    5, Code: "SAVE20", DiscountType: "amount", DiscountValue: 20000,
		MinSpend: 50000, UsageLimit: 50, ExpiresAt: time.Now().Add(24 * time.Hour),
	})

	require.NoError(t, err)
	require.Equal(t, int64(5), res.ID)
	require.Equal(t, "SAVE20", res.Code)
}

func TestVoucherUsecaseImpl_Update_Fail_AlreadyRedeemed(t *testing.T) {
	f := newVoucherUsecase(t)
	f.DB.ExpectBegin()
	f.DB.ExpectRollback()
	f.Voucher.FindByIDForUpdateFunc = func(ctx context.Context, db *gorm.DB, voucher *entity.Voucher, id int64) error {
		voucher.ID = id
		voucher.UsedCount = 3
		return nil
	}

	_, err := f.Usecase.Update(context.Background(), dto.UpdateVoucherRequest{
		Actor: dto.Actor{UserID: 1, IsAdmin: true},
		ID:    5, Code: "SAVE20", DiscountType: "amount", DiscountValue: 20000,
		ExpiresAt: time.Now().Add(24 * time.Hour),
	})

	require.Error(t, err)
	require.Equal(t, http.StatusConflict, errkit.GetHTTPError(err).HTTPCode)
}

func TestVoucherUsecaseImpl_Delete_Success(t *testing.T) {
	f := newVoucherUsecase(t)
	f.Voucher.FindByIDFunc = func(ctx context.Context, db *gorm.DB, voucher *entity.Voucher, id int64) error {
		voucher.ID = id
		return nil
	}
	f.Voucher.DeleteFunc = func(ctx context.Context, db *gorm.DB, voucher *entity.Voucher) error {
		require.Equal(t, int64(7), voucher.ID)
		return nil
	}

	err := f.Usecase.Delete(context.Background(), dto.DeleteVoucherRequest{Actor: dto.Actor{UserID: 1, IsAdmin: true}, ID: 7})

	require.NoError(t, err)
}

func TestVoucherUsecaseImpl_GetByID_Success(t *testing.T) {
	f := newVoucherUsecase(t)
	f.Voucher.FindByIDFunc = func(ctx context.Context, db *gorm.DB, voucher *entity.Voucher, id int64) error {
		*voucher = entity.Voucher{ID: id, Code: "SAVE10", DiscountType: "amount", DiscountValue: 50000, MinSpend: 100000, UsageLimit: 100, UsedCount: 2}
		return nil
	}

	res, err := f.Usecase.GetByID(context.Background(), dto.GetVoucherRequest{ID: 11})

	require.NoError(t, err)
	require.Equal(t, int64(11), res.ID)
	require.Equal(t, int64(2), res.UsedCount)
}

func TestVoucherUsecaseImpl_List_Success(t *testing.T) {
	f := newVoucherUsecase(t)
	f.Voucher.FindPageFunc = func(ctx context.Context, db *gorm.DB, voucherList *entity.VoucherList, _ *int64, cursor pagination.Cursor, hasCursor bool, limit int) error {
		require.Equal(t, 21, limit)
		*voucherList = entity.VoucherList{
			{ID: 2, Code: "SAVE20", DiscountType: "percent", DiscountValue: 20},
			{ID: 1, Code: "SAVE10", DiscountType: "amount", DiscountValue: 50000},
		}
		return nil
	}

	res, err := f.Usecase.List(context.Background(), dto.ListVouchersRequest{})

	require.NoError(t, err)
	require.Len(t, res.Items, 2)
	require.Equal(t, "SAVE20", res.Items[0].Code)
	require.False(t, res.HasMore)
	require.Equal(t, "", res.NextCursor)
}

func TestVoucherUsecaseImpl_SellerOwnsTheVoucher(t *testing.T) {
	f := newVoucherUsecase(t)
	f.DB.ExpectBegin()
	f.DB.ExpectRollback()
	owner, other := dto.Actor{UserID: 7}, dto.Actor{UserID: 8}
	f.Voucher.CreateFunc = func(context.Context, *gorm.DB, *entity.Voucher) error { return nil }
	f.Voucher.FindByIDFunc = func(_ context.Context, _ *gorm.DB, voucher *entity.Voucher, id int64) error {
		*voucher = entity.Voucher{ID: id, SellerID: &owner.UserID}
		return nil
	}
	f.Voucher.FindByIDForUpdateFunc = f.Voucher.FindByIDFunc
	f.Voucher.DeleteFunc = func(context.Context, *gorm.DB, *entity.Voucher) error { return nil }
	ctx := context.Background()

	res, err := f.Usecase.Create(ctx, dto.CreateVoucherRequest{Actor: owner, Code: "A", DiscountType: "amount", DiscountValue: 1, ExpiresAt: time.Now().Add(time.Hour)})
	require.NoError(t, err)
	require.Equal(t, &owner.UserID, res.SellerID)
	require.Equal(t, int64(1), res.PerUserLimit, "one use for each buyer is the default")

	_, err = f.Usecase.Update(ctx, dto.UpdateVoucherRequest{Actor: other, ID: 3, Code: "A", DiscountType: "amount", DiscountValue: 1, ExpiresAt: time.Now().Add(time.Hour)})
	require.Equal(t, http.StatusForbidden, errkit.GetHTTPError(err).HTTPCode)
	err = f.Usecase.Delete(ctx, dto.DeleteVoucherRequest{Actor: other, ID: 3})
	require.Equal(t, http.StatusForbidden, errkit.GetHTTPError(err).HTTPCode)
	require.NoError(t, f.Usecase.Delete(ctx, dto.DeleteVoucherRequest{Actor: owner, ID: 3}))
	require.NoError(t, f.DB.ExpectationsWereMet())
}

func TestVoucherUsecaseImpl_Create_ChecksTheVoucher(t *testing.T) {
	f := newVoucherUsecase(t)
	now := time.Now()
	for want, change := range map[string]func(*dto.CreateVoucherRequest){
		"a voucher code has only letters and digits": func(r *dto.CreateVoucherRequest) { r.Code = "SAVE 10" },
		"the voucher must end in the future":         func(r *dto.CreateVoucherRequest) { r.ExpiresAt = now.Add(-time.Minute) },
		"the voucher must end after it starts":       func(r *dto.CreateVoucherRequest) { r.StartsAt = new(r.ExpiresAt.Add(time.Hour)) },
	} {
		req := validCreateVoucherRequest()
		change(&req)
		_, err := f.Usecase.Create(context.Background(), req)
		require.ErrorContains(t, err, want)
	}

	f.Voucher.CreateFunc = func(_ context.Context, _ *gorm.DB, voucher *entity.Voucher) error {
		require.Equal(t, "SAVE10", voucher.Code)
		require.Zero(t, voucher.MaxDiscount, "only a percent voucher has a maximum")
		require.False(t, voucher.StartsAt.IsZero(), "a voucher without a start works now")
		return nil
	}
	req := validCreateVoucherRequest()
	req.Code, req.MaxDiscount = " save10 ", 500
	_, err := f.Usecase.Create(context.Background(), req)
	require.NoError(t, err)
}

func TestVoucherUsecaseImpl_Update_UsedVoucherGetsOnlyALimitAndAnEnd(t *testing.T) {
	saved := entity.Voucher{ID: 5, Code: "SAVE10", DiscountType: "amount", DiscountValue: 500, PerUserLimit: 1, UsageLimit: 10, UsedCount: 3, StartsAt: time.Now().Add(-time.Hour), ExpiresAt: time.Now().Add(time.Hour)}
	same := dto.UpdateVoucherRequest{Actor: dto.Actor{UserID: 1, IsAdmin: true}, ID: 5, Code: "SAVE10", DiscountType: "amount", DiscountValue: 500, UsageLimit: 20, ExpiresAt: time.Now().Add(48 * time.Hour)}
	for _, test := range []struct {
		change func(*dto.UpdateVoucherRequest)
		want   string
	}{
		{func(*dto.UpdateVoucherRequest) {}, ""},
		{func(r *dto.UpdateVoucherRequest) { r.UsageLimit = 0 }, ""},
		{func(r *dto.UpdateVoucherRequest) { r.UsageLimit = 2 }, "the voucher was already used more often"},
		{func(r *dto.UpdateVoucherRequest) { r.DiscountValue = 100 }, "voucher already redeemed"},
		{func(r *dto.UpdateVoucherRequest) { r.StartsAt = new(time.Now()) }, "voucher already redeemed"},
	} {
		f := newVoucherUsecase(t)
		f.DB.ExpectBegin()
		f.DB.ExpectCommit()
		f.Voucher.FindByIDForUpdateFunc = func(_ context.Context, _ *gorm.DB, voucher *entity.Voucher, _ int64) error {
			*voucher = saved
			return nil
		}
		f.Voucher.UpdateFunc = func(context.Context, *gorm.DB, *entity.Voucher) error { return nil }
		req := same
		test.change(&req)
		_, err := f.Usecase.Update(context.Background(), req)
		if test.want == "" {
			require.NoError(t, err)
			continue
		}
		require.ErrorContains(t, err, test.want)
	}
}
