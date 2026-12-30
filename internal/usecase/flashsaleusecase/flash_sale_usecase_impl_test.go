package flashsaleusecase_test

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

func validCreateFlashSaleRequest() dto.CreateFlashSaleRequest {
	now := time.Now()
	return dto.CreateFlashSaleRequest{
		Actor:    dto.Actor{UserID: 1, IsAdmin: true},
		Name:     "Midnight Sale",
		StartsAt: now.Add(-time.Hour),
		EndsAt:   now.Add(2 * time.Hour),
		Variants: []dto.FlashSaleVariantRequest{
			{VariantID: 42, FlashPrice: 100000, FlashStock: 10},
		},
	}
}

func TestFlashSaleUsecaseImpl_Create_Success(t *testing.T) {
	f := newFlashUsecase(t)
	stubBeginCommit(f)

	f.Variant.FindByIDFunc = func(ctx context.Context, db *gorm.DB, variant *entity.ProductVariant, id int64) error {
		require.Equal(t, int64(42), id)
		variant.ID = id
		variant.Price = 150000
		variant.Stock = 20
		return nil
	}
	f.Flash.CreateFunc = func(ctx context.Context, db *gorm.DB, sale *entity.FlashSale) error {
		sale.ID = 3
		require.Equal(t, "Midnight Sale", sale.Name)
		require.Len(t, sale.Variants, 1)
		require.Equal(t, int64(42), sale.Variants[0].VariantID)
		require.Equal(t, int64(100000), sale.Variants[0].FlashPrice)
		require.Equal(t, int64(10), sale.Variants[0].FlashStock)
		return nil
	}
	f.Flash.FindByIDFunc = func(ctx context.Context, db *gorm.DB, sale *entity.FlashSale, id int64) error {
		require.Equal(t, int64(3), id)
		*sale = entity.FlashSale{
			ID: 3, Name: "Midnight Sale",
			Variants: []entity.FlashSaleVariant{{ID: 9, FlashSaleID: 3, VariantID: 42, FlashPrice: 100000, FlashStock: 10}},
		}
		return nil
	}

	res, err := f.Usecase.Create(context.Background(), validCreateFlashSaleRequest())

	require.NoError(t, err)
	require.Equal(t, int64(3), res.ID)
	require.Len(t, res.Variants, 1)
	require.Equal(t, int64(100000), res.Variants[0].FlashPrice)
}

func TestFlashSaleUsecaseImpl_Create_Fail_EndBeforeStart(t *testing.T) {
	f := newFlashUsecase(t)
	req := validCreateFlashSaleRequest()
	req.EndsAt = req.StartsAt.Add(-time.Hour)

	_, err := f.Usecase.Create(context.Background(), req)

	require.Error(t, err)
	require.Equal(t, http.StatusBadRequest, errkit.GetHTTPError(err).HTTPCode)
}

func TestFlashSaleUsecaseImpl_Create_Fail_DuplicateVariant(t *testing.T) {
	f := newFlashUsecase(t)
	req := validCreateFlashSaleRequest()
	req.Variants = []dto.FlashSaleVariantRequest{
		{VariantID: 42, FlashPrice: 100000, FlashStock: 10},
		{VariantID: 42, FlashPrice: 90000, FlashStock: 5},
	}

	_, err := f.Usecase.Create(context.Background(), req)

	require.Error(t, err)
	require.Equal(t, http.StatusBadRequest, errkit.GetHTTPError(err).HTTPCode)
}

func TestFlashSaleUsecaseImpl_Create_Fail_UnknownVariant(t *testing.T) {
	f := newFlashUsecase(t)
	f.DB.ExpectBegin()
	f.DB.ExpectRollback()
	f.Variant.FindByIDFunc = func(ctx context.Context, db *gorm.DB, variant *entity.ProductVariant, id int64) error {
		return assert.AnError
	}

	_, err := f.Usecase.Create(context.Background(), validCreateFlashSaleRequest())

	require.Error(t, err)
}

func TestFlashSaleUsecaseImpl_Update_Success(t *testing.T) {
	f := newFlashUsecase(t)
	f.DB.ExpectBegin()
	f.DB.ExpectCommit()
	f.Flash.FindByIDForUpdateFunc = func(ctx context.Context, db *gorm.DB, sale *entity.FlashSale, id int64) error {
		sale.ID = id
		sale.Name = "Old Name"
		return nil
	}
	f.Flash.UpdateFunc = func(ctx context.Context, db *gorm.DB, sale *entity.FlashSale) error {
		require.Equal(t, int64(3), sale.ID)
		require.Equal(t, "New Name", sale.Name)
		return nil
	}
	f.Flash.FindByIDFunc = func(ctx context.Context, db *gorm.DB, sale *entity.FlashSale, id int64) error {
		sale.ID = id
		sale.Name = "New Name"
		sale.Variants = []entity.FlashSaleVariant{{ID: 9, VariantID: 42, FlashPrice: 100000, FlashStock: 10}}
		return nil
	}

	now := time.Now()
	res, err := f.Usecase.Update(context.Background(), dto.UpdateFlashSaleRequest{
		Actor: dto.Actor{UserID: 1, IsAdmin: true},
		ID:    3, Name: "New Name", StartsAt: now, EndsAt: now.Add(3 * time.Hour),
	})

	require.NoError(t, err)
	require.Equal(t, "New Name", res.Name)
	require.Len(t, res.Variants, 1)
}

func TestFlashSaleUsecaseImpl_Delete_Success(t *testing.T) {
	f := newFlashUsecase(t)
	f.Flash.FindByIDFunc = func(ctx context.Context, db *gorm.DB, sale *entity.FlashSale, id int64) error {
		sale.ID = id
		return nil
	}
	f.Flash.DeleteFunc = func(ctx context.Context, db *gorm.DB, sale *entity.FlashSale) error {
		require.Equal(t, int64(3), sale.ID)
		return nil
	}

	err := f.Usecase.Delete(context.Background(), dto.DeleteFlashSaleRequest{Actor: dto.Actor{UserID: 1, IsAdmin: true}, ID: 3})

	require.NoError(t, err)
}

func TestFlashSaleUsecaseImpl_List_Success(t *testing.T) {
	f := newFlashUsecase(t)
	f.Flash.FindPageFunc = func(ctx context.Context, db *gorm.DB, saleList *entity.FlashSaleList, _ *int64, cursor pagination.Cursor, hasCursor bool, limit int) error {
		require.Equal(t, 21, limit)
		*saleList = entity.FlashSaleList{
			{ID: 3, Name: "Midnight Sale", Variants: []entity.FlashSaleVariant{{ID: 9, VariantID: 42, FlashPrice: 100000}}},
		}
		return nil
	}

	res, err := f.Usecase.List(context.Background(), dto.ListFlashSalesRequest{})

	require.NoError(t, err)
	require.Len(t, res.Items, 1)
	require.Equal(t, "Midnight Sale", res.Items[0].Name)
	require.False(t, res.HasMore)
}

func TestFlashSaleUsecaseImpl_SellerOwnsTheSale(t *testing.T) {
	for userID, allowed := range map[int64]bool{7: true, 8: false} {
		f := newFlashUsecase(t)
		f.DB.ExpectBegin()
		if allowed {
			f.DB.ExpectCommit()
		} else {
			f.DB.ExpectRollback()
		}
		f.Variant.FindByIDFunc = func(_ context.Context, _ *gorm.DB, variant *entity.ProductVariant, id int64) error {
			*variant = entity.ProductVariant{ID: id, ProductID: 5, Price: 150000, Stock: 20}
			return nil
		}
		f.Flash.CreateFunc = func(_ context.Context, _ *gorm.DB, sale *entity.FlashSale) error {
			require.Equal(t, &userID, sale.SellerID)
			return nil
		}
		f.Flash.FindByIDFunc = func(_ context.Context, _ *gorm.DB, sale *entity.FlashSale, _ int64) error {
			*sale = entity.FlashSale{ID: 3, SellerID: new(int64(7))}
			return nil
		}
		f.Flash.DeleteFunc = func(context.Context, *gorm.DB, *entity.FlashSale) error { return nil }

		req := validCreateFlashSaleRequest()
		req.Actor = dto.Actor{UserID: userID}
		_, createErr := f.Usecase.Create(context.Background(), req)
		deleteErr := f.Usecase.Delete(context.Background(), dto.DeleteFlashSaleRequest{Actor: req.Actor, ID: 3})
		for _, err := range []error{createErr, deleteErr} {
			if allowed {
				require.NoError(t, err)
			} else {
				require.Equal(t, http.StatusForbidden, errkit.GetHTTPError(err).HTTPCode)
			}
		}
		require.NoError(t, f.DB.ExpectationsWereMet())
	}
}

func TestFlashSaleUsecaseImpl_RefusesASaleThatCannotRun(t *testing.T) {
	f := newFlashUsecase(t)
	f.DB.ExpectBegin()
	f.DB.ExpectRollback()
	f.Variant.FindByIDFunc = func(_ context.Context, _ *gorm.DB, variant *entity.ProductVariant, id int64) error {
		*variant = entity.ProductVariant{ID: id, Price: 150000, Stock: 20}
		return nil
	}
	f.Flash.FindOverlappingFunc = func(_ context.Context, _ *gorm.DB, taken *[]int64, sale entity.FlashSale) error {
		*taken = []int64{sale.Variants[0].VariantID}
		return nil
	}

	_, err := f.Usecase.Create(context.Background(), validCreateFlashSaleRequest())
	require.ErrorContains(t, err, "a product is in another flash sale at this time")

	ended := validCreateFlashSaleRequest()
	ended.EndsAt = time.Now().Add(-time.Minute)
	_, err = f.Usecase.Create(context.Background(), ended)
	require.ErrorContains(t, err, "the flash sale must end in the future")
}
