package e2etest

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/internal/inbound/http/response"
	"github.com/Hidayathamir/storee/internal/outbound/repository"
	"github.com/Hidayathamir/storee/internal/usecase/productvariantusecase"
	"github.com/stretchr/testify/require"
)

type variantGuard struct {
	usecase productvariantusecase.ProductVariantUsecase
}

func newProductVariantGuard() *variantGuard {
	repo := repository.NewProductVariantRepository(config.NewConfig())
	productRepo := repository.NewProductRepository(config.NewConfig())
	flashRepo := repository.NewFlashSaleRepository(config.NewConfig())
	return &variantGuard{usecase: productvariantusecase.NewProductVariantUsecase(cfg, db, repo, productRepo, flashRepo, nil)}
}

func (g *variantGuard) Decrement(ctx context.Context, variantID int64, quantity int64) error {
	return g.usecase.DecrementStock(ctx, dto.DecrementVariantStockRequest{VariantID: variantID, Quantity: quantity})
}

func doVariantRequest(t *testing.T, token, method, path string, body any) (int, []byte) {
	t.Helper()
	return doProductRequest(t, token, method, path, body)
}

func TestProductVariantFlow(t *testing.T) {
	ClearAll()

	token := registerAndLoginDefaultUser(t)

	status, data := doProductRequest(t, adminToken(t), http.MethodPost, "/api/categories", categoryRequest("Electronics", "electronics", nil))
	require.Equal(t, http.StatusOK, status, string(data))
	categoryBody := &response.WebResponse[dto.CategoryResponse]{}
	require.NoError(t, json.Unmarshal(data, categoryBody))
	categoryID := categoryBody.Data.ID
	require.NotZero(t, categoryID)

	status, data = doProductRequest(t, token, http.MethodPost, "/api/products", dto.CreateProductRequest{
		Name: "Phone X", Slug: "phone-x", Description: "A phone", CategoryID: categoryID, Status: "active",
	})
	require.Equal(t, http.StatusOK, status, string(data))
	created := &response.WebResponse[dto.ProductResponse]{}
	require.NoError(t, json.Unmarshal(data, created))
	productID := created.Data.ID
	require.NotZero(t, productID)
	require.Nil(t, created.Data.Price)

	// Create two variants with different prices.
	status, data = doVariantRequest(t, token, http.MethodPost, fmt.Sprintf("/api/products/%d/variants", productID), dto.CreateProductVariantRequest{
		SKU: "PHONE-RED-M", Price: 150000, Stock: 12,
		Options: []dto.VariantOption{{Name: "color", Value: "red"}, {Name: "size", Value: "M"}},
	})
	require.Equal(t, http.StatusOK, status, string(data))
	variant1 := &response.WebResponse[dto.ProductVariantResponse]{}
	require.NoError(t, json.Unmarshal(data, variant1))
	require.Equal(t, "PHONE-RED-M", variant1.Data.SKU)
	require.Equal(t, int64(150000), variant1.Data.Price)
	require.Len(t, variant1.Data.Options, 2)

	status, data = doVariantRequest(t, token, http.MethodPost, fmt.Sprintf("/api/products/%d/variants", productID), dto.CreateProductVariantRequest{
		SKU: "PHONE-BLUE-M", Price: 120000, Stock: 5,
		Options: []dto.VariantOption{{Name: "color", Value: "blue"}, {Name: "size", Value: "M"}},
	})
	require.Equal(t, http.StatusOK, status, string(data))
	variant2 := &response.WebResponse[dto.ProductVariantResponse]{}
	require.NoError(t, json.Unmarshal(data, variant2))
	variant2ID := variant2.Data.ID
	require.NotZero(t, variant2ID)

	// The buyer picks a variant by its options, so the product page needs them.
	product := getProduct(t, token, productID)
	require.Len(t, product.Variants, 2)
	require.Equal(t, variant1.Data.Options, product.Variants[0].Options)
	require.Equal(t, variant2.Data.Options, product.Variants[1].Options)

	// Duplicate SKU across products is a conflict.
	status, data = doVariantRequest(t, token, http.MethodPost, fmt.Sprintf("/api/products/%d/variants", productID), dto.CreateProductVariantRequest{
		SKU: "PHONE-RED-M", Price: 100000, Stock: 1,
	})
	require.Equal(t, http.StatusConflict, status, string(data))

	// Product price equals the min variant price (guest + owner reads).
	status, data = doProductRequest(t, "", http.MethodGet, fmt.Sprintf("/api/products/%d", productID), nil)
	require.Equal(t, http.StatusOK, status, string(data))
	detail := &response.WebResponse[dto.ProductResponse]{}
	require.NoError(t, json.Unmarshal(data, detail))
	require.NotNil(t, detail.Data.Price)
	require.Equal(t, int64(120000), *detail.Data.Price)

	guestList := listProducts(t, "", "")
	require.NotEmpty(t, guestList.Items)
	found := false
	for _, item := range guestList.Items {
		if item.ID == productID {
			found = true
			require.NotNil(t, item.Price)
			require.Equal(t, int64(120000), *item.Price)
		}
	}
	require.True(t, found)

	// List variants.
	status, data = doVariantRequest(t, token, http.MethodGet, fmt.Sprintf("/api/products/%d/variants", productID), nil)
	require.Equal(t, http.StatusOK, status, string(data))
	listed := &response.WebResponse[dto.ListProductVariantsResponse]{}
	require.NoError(t, json.Unmarshal(data, listed))
	require.Len(t, listed.Data.Items, 2)

	// Update the cheaper variant price up; min follows.
	status, data = doVariantRequest(t, token, http.MethodPut, fmt.Sprintf("/api/variants/%d", variant2ID), dto.UpdateProductVariantRequest{
		SKU: "PHONE-BLUE-M", Price: 160000, Stock: new(int64(5)), ExpectedStock: new(int64(5)),
		Options: []dto.VariantOption{{Name: "color", Value: "blue"}},
	})
	require.Equal(t, http.StatusOK, status, string(data))

	// PUT options must persist.
	status, data = doVariantRequest(t, token, http.MethodGet, fmt.Sprintf("/api/products/%d/variants", productID), nil)
	require.Equal(t, http.StatusOK, status, string(data))
	require.NoError(t, json.Unmarshal(data, listed))
	foundUpdated := false
	for _, item := range listed.Data.Items {
		if item.ID == variant2ID {
			foundUpdated = true
			require.Equal(t, []dto.VariantOption{{Name: "color", Value: "blue"}}, item.Options)
		}
	}
	require.True(t, foundUpdated)

	status, data = doProductRequest(t, "", http.MethodGet, fmt.Sprintf("/api/products/%d", productID), nil)
	require.Equal(t, http.StatusOK, status, string(data))
	require.NoError(t, json.Unmarshal(data, detail))
	require.Equal(t, int64(150000), *detail.Data.Price)

	// Delete one variant; deleted SKU can be reused.
	status, data = doVariantRequest(t, token, http.MethodDelete, fmt.Sprintf("/api/variants/%d", variant2ID), nil)
	require.Equal(t, http.StatusOK, status, string(data))

	status, data = doVariantRequest(t, token, http.MethodPost, fmt.Sprintf("/api/products/%d/variants", productID), dto.CreateProductVariantRequest{
		SKU: "PHONE-BLUE-M", Price: 160000, Stock: 5,
	})
	require.Equal(t, http.StatusOK, status, string(data))

	// SKU is unique across products, not only within one product.
	status, data = doProductRequest(t, token, http.MethodPost, "/api/products", dto.CreateProductRequest{
		Name: "Phone Y", Slug: "phone-y", Description: "A phone", CategoryID: categoryID, Status: "active",
	})
	require.Equal(t, http.StatusOK, status, string(data))
	other := &response.WebResponse[dto.ProductResponse]{}
	require.NoError(t, json.Unmarshal(data, other))
	status, data = doVariantRequest(t, token, http.MethodPost, fmt.Sprintf("/api/products/%d/variants", other.Data.ID), dto.CreateProductVariantRequest{
		SKU: "PHONE-RED-M", Price: 100000, Stock: 1,
	})
	require.Equal(t, http.StatusConflict, status, string(data))

	// Variant stock decrement path against the real DB.
	guard := newProductVariantGuard()
	require.NoError(t, guard.Decrement(context.Background(), variant1.Data.ID, 2))
	require.Error(t, guard.Decrement(context.Background(), variant1.Data.ID, 99999))

	// Deleting the product soft-deletes its variants (list then 404s, and
	// the variant rows themselves are soft-deleted in the DB).
	status, data = doProductRequest(t, token, http.MethodDelete, fmt.Sprintf("/api/products/%d", productID), nil)
	require.Equal(t, http.StatusOK, status, string(data))

	status, data = doVariantRequest(t, token, http.MethodGet, fmt.Sprintf("/api/products/%d/variants", productID), nil)
	require.Equal(t, http.StatusNotFound, status, string(data))

	var liveVariants int64
	require.NoError(t, db.Model(&entity.ProductVariant{}).Where("product_id = ?", productID).Where("deleted_at IS NULL").Count(&liveVariants).Error)
	require.Equal(t, int64(0), liveVariants)
}
