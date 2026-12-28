package productvariantusecase_test

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func validCreateVariantRequest() dto.CreateProductVariantRequest {
	return dto.CreateProductVariantRequest{
		Actor:     dto.Actor{UserID: 1, IsAdmin: true},
		ProductID: 7,
		SKU:       "PHONE-RED-M",
		Price:     150000,
		Stock:     12,
		Options: []dto.VariantOption{
			{Name: "color", Value: "red"},
			{Name: "size", Value: "M"},
		},
	}
}

func stubProductFound(t *testing.T, f variantFakes) {
	t.Helper()
	f.Product.FindByIDFunc = func(ctx context.Context, db *gorm.DB, product *entity.Product, id int64) error {
		require.Equal(t, int64(7), id)
		product.ID = id
		return nil
	}
}

func TestProductVariantUsecaseImpl_Create_Success(t *testing.T) {
	f := newVariantUsecase(t)
	stubBeginCommit(f)
	stubProductFound(t, f)

	f.Variant.CreateFunc = func(ctx context.Context, db *gorm.DB, variant *entity.ProductVariant) error {
		variant.ID = 42
		require.Equal(t, int64(7), variant.ProductID)
		require.Equal(t, "PHONE-RED-M", variant.SKU)
		require.Equal(t, int64(150000), variant.Price)
		require.Equal(t, int64(12), variant.Stock)
		require.Len(t, variant.Options, 2)
		require.Equal(t, "color", variant.Options[0].OptionName)
		require.Equal(t, "red", variant.Options[0].OptionValue)
		return nil
	}
	f.Variant.FindByIDFunc = func(ctx context.Context, db *gorm.DB, variant *entity.ProductVariant, id int64) error {
		require.Equal(t, int64(42), id)
		*variant = entity.ProductVariant{
			ID: 42, ProductID: 7, SKU: "PHONE-RED-M", Price: 150000, Stock: 12,
			Options: []entity.ProductVariantOption{
				{VariantID: 42, OptionName: "color", OptionValue: "red"},
				{VariantID: 42, OptionName: "size", OptionValue: "M"},
			},
		}
		return nil
	}

	res, err := f.Usecase.Create(context.Background(), validCreateVariantRequest())

	require.NoError(t, err)
	require.Equal(t, int64(42), res.ID)
	require.Equal(t, int64(7), res.ProductID)
	require.Equal(t, int64(150000), res.Price)
	require.Equal(t, []dto.VariantOption{{Name: "color", Value: "red"}, {Name: "size", Value: "M"}}, res.Options)
}

func TestProductVariantUsecaseImpl_Create_ReindexesProduct(t *testing.T) {
	f := newVariantUsecase(t)
	f.Product.FindByIDFunc = func(ctx context.Context, db *gorm.DB, product *entity.Product, id int64) error {
		require.Equal(t, int64(7), id)
		product.ID = id
		product.Variants = []entity.ProductVariant{{ProductID: id, Price: 150000, Stock: 12}}
		return nil
	}
	f.Variant.CreateFunc = func(ctx context.Context, db *gorm.DB, variant *entity.ProductVariant) error {
		variant.ID = 42
		return nil
	}
	f.Variant.FindByIDFunc = func(ctx context.Context, db *gorm.DB, variant *entity.ProductVariant, id int64) error {
		*variant = entity.ProductVariant{ID: 42, ProductID: 7, SKU: "PHONE-RED-M", Price: 150000, Stock: 12}
		return nil
	}
	stubBeginCommit(f)

	_, err := f.Usecase.Create(context.Background(), validCreateVariantRequest())

	require.NoError(t, err)
	calls := f.Changed.SendProductChangedCalls()
	require.Len(t, calls, 1, "variant create must reindex its product so price and stock reach search")
	require.Equal(t, int64(7), calls[0].Event.ProductID)
}

func TestProductVariantUsecaseImpl_Create_Fail_DuplicateOptionName(t *testing.T) {
	f := newVariantUsecase(t)
	req := validCreateVariantRequest()
	req.Options = []dto.VariantOption{{Name: "color", Value: "red"}, {Name: "color", Value: "blue"}}

	_, err := f.Usecase.Create(context.Background(), req)

	require.Error(t, err)
	require.Equal(t, http.StatusBadRequest, errkit.GetHTTPError(err).HTTPCode)
}

func TestProductVariantUsecaseImpl_Create_Fail_UnknownProduct(t *testing.T) {
	f := newVariantUsecase(t)
	f.Product.FindByIDFunc = func(ctx context.Context, db *gorm.DB, product *entity.Product, id int64) error {
		return assert.AnError
	}

	_, err := f.Usecase.Create(context.Background(), validCreateVariantRequest())

	require.Error(t, err)
}

func TestProductVariantUsecaseImpl_Create_Fail_DuplicateSKU(t *testing.T) {
	f := newVariantUsecase(t)
	f.DB.ExpectBegin()
	f.DB.ExpectRollback()
	stubProductFound(t, f)
	f.Variant.CreateFunc = func(ctx context.Context, db *gorm.DB, variant *entity.ProductVariant) error {
		return errkit.SetCode(assert.AnError, http.StatusConflict)
	}

	_, err := f.Usecase.Create(context.Background(), validCreateVariantRequest())

	require.Error(t, err)
	require.Equal(t, http.StatusConflict, errkit.GetHTTPError(err).HTTPCode)
}

func TestProductVariantUsecaseImpl_Update_Success(t *testing.T) {
	f := newVariantUsecase(t)
	stubBeginCommit(f)

	f.Variant.FindByIDForUpdateFunc = func(ctx context.Context, db *gorm.DB, variant *entity.ProductVariant, id int64) error {
		require.Equal(t, int64(42), id)
		variant.ID = 42
		variant.ProductID = 7
		variant.SKU = "OLD"
		variant.Stock = 12
		return nil
	}
	replaceCalled := false
	f.Variant.ReplaceOptionsFunc = func(ctx context.Context, db *gorm.DB, variantID int64, options []entity.ProductVariantOption) error {
		replaceCalled = true
		require.Equal(t, int64(42), variantID)
		require.Len(t, options, 1)
		require.Equal(t, entity.ProductVariantOption{VariantID: 42, OptionName: "color", OptionValue: "red"}, options[0])
		return nil
	}
	f.Variant.UpdateFunc = func(ctx context.Context, db *gorm.DB, variant *entity.ProductVariant) error {
		require.Equal(t, "PHONE-RED-M", variant.SKU)
		require.Equal(t, int64(7), variant.ProductID)
		require.Equal(t, int64(140000), variant.Price)
		require.Equal(t, int64(20), variant.Stock)
		require.Len(t, variant.Options, 1)
		return nil
	}
	f.Variant.FindByIDFunc = func(ctx context.Context, db *gorm.DB, variant *entity.ProductVariant, id int64) error {
		*variant = entity.ProductVariant{
			ID: 42, ProductID: 7, SKU: "PHONE-RED-M", Price: 140000, Stock: 20,
			Options: []entity.ProductVariantOption{{VariantID: 42, OptionName: "color", OptionValue: "red"}},
		}
		return nil
	}

	res, err := f.Usecase.Update(context.Background(), dto.UpdateProductVariantRequest{
		Actor: dto.Actor{UserID: 1, IsAdmin: true},
		ID:    42, SKU: "PHONE-RED-M", Price: 140000, Stock: new(int64(20)), ExpectedStock: new(int64(12)),
		Options: []dto.VariantOption{{Name: "color", Value: "red"}},
	})

	require.NoError(t, err)
	require.True(t, replaceCalled)
	require.Equal(t, "PHONE-RED-M", res.SKU)
	require.Equal(t, int64(140000), res.Price)
	require.Equal(t, []dto.VariantOption{{Name: "color", Value: "red"}}, res.Options)
}

func TestProductVariantUsecaseImpl_Update_KeepsSoldStock(t *testing.T) {
	for name, tc := range map[string]struct {
		stock, expected *int64
		status          int
	}{
		"stock omitted":          {nil, nil, 0},
		"expected stock missing": {new(int64(10)), nil, http.StatusBadRequest},
		"stock sold meanwhile":   {new(int64(10)), new(int64(10)), http.StatusConflict},
	} {
		t.Run(name, func(t *testing.T) {
			f := newVariantUsecase(t)
			switch tc.status {
			case 0:
				stubBeginCommit(f)
			case http.StatusConflict:
				f.DB.ExpectBegin()
				f.DB.ExpectRollback()
			}
			f.Variant.FindByIDForUpdateFunc = func(_ context.Context, _ *gorm.DB, variant *entity.ProductVariant, _ int64) error {
				*variant = entity.ProductVariant{ID: 42, ProductID: 7, Stock: 7}
				return nil
			}
			f.Variant.FindByIDFunc = f.Variant.FindByIDForUpdateFunc
			f.Variant.ReplaceOptionsFunc = func(context.Context, *gorm.DB, int64, []entity.ProductVariantOption) error { return nil }
			f.Variant.UpdateFunc = func(_ context.Context, _ *gorm.DB, variant *entity.ProductVariant) error {
				require.Equal(t, int64(7), variant.Stock)
				return nil
			}
			_, err := f.Usecase.Update(context.Background(), dto.UpdateProductVariantRequest{Actor: dto.Actor{UserID: 1, IsAdmin: true}, ID: 42, SKU: "SKU", Price: 5, Stock: tc.stock, ExpectedStock: tc.expected})
			if tc.status == 0 {
				require.NoError(t, err)
				return
			}
			require.Error(t, err)
			require.Equal(t, tc.status, errkit.GetHTTPError(err).HTTPCode)
			require.Empty(t, f.Variant.UpdateCalls())
		})
	}
}

func TestProductVariantUsecaseImpl_Delete_Success(t *testing.T) {
	f := newVariantUsecase(t)
	stubBeginCommit(f)
	t.Cleanup(func() { require.Len(t, f.Changed.SendProductChangedCalls(), 1) })

	f.Variant.FindByIDFunc = func(ctx context.Context, db *gorm.DB, variant *entity.ProductVariant, id int64) error {
		variant.ID = id
		return nil
	}
	f.Variant.DeleteFunc = func(ctx context.Context, db *gorm.DB, variant *entity.ProductVariant) error {
		require.Equal(t, int64(42), variant.ID)
		return nil
	}

	err := f.Usecase.Delete(context.Background(), dto.DeleteProductVariantRequest{Actor: dto.Actor{UserID: 1, IsAdmin: true}, ID: 42})
	require.NoError(t, err)
}

func TestProductVariantUsecaseImpl_ListByProduct_Success(t *testing.T) {
	f := newVariantUsecase(t)
	stubProductFound(t, f)

	f.Variant.FindByProductIDFunc = func(ctx context.Context, db *gorm.DB, variantList *entity.ProductVariantList, productID int64) error {
		require.Equal(t, int64(7), productID)
		*variantList = entity.ProductVariantList{
			{ID: 1, ProductID: 7, SKU: "A", Price: 100, Stock: 1, Options: []entity.ProductVariantOption{{VariantID: 1, OptionName: "color", OptionValue: "red"}}},
			{ID: 2, ProductID: 7, SKU: "B", Price: 90, Stock: 2},
		}
		return nil
	}

	res, err := f.Usecase.ListByProduct(context.Background(), dto.ListProductVariantsRequest{Actor: dto.Actor{UserID: 1, IsAdmin: true}, ProductID: 7})

	require.NoError(t, err)
	require.Len(t, res.Items, 2)
	require.Equal(t, "A", res.Items[0].SKU)
	require.Equal(t, "red", res.Items[0].Options[0].Value)
	require.Empty(t, res.Items[1].Options)
}

func TestProductVariantUsecaseImpl_DecrementStock_SuccessByDelegation(t *testing.T) {
	f := newVariantUsecase(t)
	stubBeginCommit(f)

	f.Variant.DecrementStockFunc = func(ctx context.Context, db *gorm.DB, variantID int64, quantity int64) error {
		require.Equal(t, int64(42), variantID)
		require.Equal(t, int64(3), quantity)
		return nil
	}

	err := f.Usecase.DecrementStock(context.Background(), dto.DecrementVariantStockRequest{VariantID: 42, Quantity: 3})
	require.NoError(t, err)
}

func TestProductVariantUsecaseImpl_DecrementStock_FailInsufficient(t *testing.T) {
	f := newVariantUsecase(t)
	f.DB.ExpectBegin()
	f.DB.ExpectRollback()

	f.Variant.DecrementStockFunc = func(ctx context.Context, db *gorm.DB, variantID int64, quantity int64) error {
		return errkit.SetMessage(errkit.SetCode(errors.New("insufficient stock"), http.StatusConflict), "insufficient stock")
	}

	err := f.Usecase.DecrementStock(context.Background(), dto.DecrementVariantStockRequest{VariantID: 42, Quantity: 99})

	require.Error(t, err)
	require.Equal(t, http.StatusConflict, errkit.GetHTTPError(err).HTTPCode)
}

func TestProductVariantUsecaseImpl_DecrementStock_FailZeroQuantity(t *testing.T) {
	f := newVariantUsecase(t)

	err := f.Usecase.DecrementStock(context.Background(), dto.DecrementVariantStockRequest{VariantID: 42, Quantity: 0})

	require.Error(t, err)
	require.Equal(t, http.StatusBadRequest, errkit.GetHTTPError(err).HTTPCode)
}

func TestProductVariantUsecaseImpl_OtherSellerIsRefused(t *testing.T) {
	f := newVariantUsecase(t)
	f.DB.ExpectBegin()
	f.DB.ExpectRollback()
	f.Product.FindByIDFunc = func(_ context.Context, _ *gorm.DB, product *entity.Product, id int64) error {
		*product = entity.Product{ID: id, SellerID: new(int64(7)), Status: entity.ProductStatusDraft}
		return nil
	}
	f.Variant.FindByIDFunc = func(_ context.Context, _ *gorm.DB, variant *entity.ProductVariant, id int64) error {
		*variant = entity.ProductVariant{ID: id, ProductID: 5}
		return nil
	}
	f.Variant.FindByIDForUpdateFunc = f.Variant.FindByIDFunc
	actor := dto.Actor{UserID: 8}
	ctx := context.Background()

	_, createErr := f.Usecase.Create(ctx, dto.CreateProductVariantRequest{Actor: actor, ProductID: 5, SKU: "X"})
	_, updateErr := f.Usecase.Update(ctx, dto.UpdateProductVariantRequest{Actor: actor, ID: 42, SKU: "X"})
	deleteErr := f.Usecase.Delete(ctx, dto.DeleteProductVariantRequest{Actor: actor, ID: 42})
	for _, err := range []error{createErr, updateErr, deleteErr} {
		require.Equal(t, http.StatusForbidden, errkit.GetHTTPError(err).HTTPCode)
	}
	_, listErr := f.Usecase.ListByProduct(ctx, dto.ListProductVariantsRequest{Actor: actor, ProductID: 5})
	require.Equal(t, http.StatusNotFound, errkit.GetHTTPError(listErr).HTTPCode, "a draft must look absent")
	require.NoError(t, f.DB.ExpectationsWereMet())
}
