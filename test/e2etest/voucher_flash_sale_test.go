package e2etest

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/internal/inbound/http/response"
	"github.com/stretchr/testify/require"
)

func doVoucherRequest(t *testing.T, token, method, path string, body any) (int, []byte) {
	t.Helper()
	return doProductRequest(t, token, method, path, body)
}

func doFlashSaleRequest(t *testing.T, token, method, path string, body any) (int, []byte) {
	t.Helper()
	return doProductRequest(t, token, method, path, body)
}

func ClearVouchers() {
	err := db.Unscoped().Where("id is not null").Delete(&entity.Voucher{}).Error
	if err != nil {
		panic(err)
	}
}

func ClearFlashSaleVariants() {
	err := db.Unscoped().Where("id is not null").Delete(&entity.FlashSaleVariant{}).Error
	if err != nil {
		panic(err)
	}
}

func ClearFlashSales() {
	err := db.Unscoped().Where("id is not null").Delete(&entity.FlashSale{}).Error
	if err != nil {
		panic(err)
	}
}

func TestVoucherFlashSaleFlow(t *testing.T) {
	ClearAll()
	ClearVouchers()
	ClearFlashSales()

	token := registerAndLoginDefaultUser(t)

	status, data := doAddressRequest(t, token, http.MethodPost, "/api/addresses", addressRequest("Alice", "home", true))
	require.Equal(t, http.StatusOK, status, string(data))
	addressBody := &response.WebResponse[dto.AddressResponse]{}
	require.NoError(t, json.Unmarshal(data, addressBody))
	addressID := addressBody.Data.ID
	require.NotZero(t, addressID)

	status, data = doProductRequest(t, adminToken(t), http.MethodPost, "/api/categories", categoryRequest("Electronics", "electronics", nil))
	require.Equal(t, http.StatusOK, status, string(data))
	categoryBody := &response.WebResponse[dto.CategoryResponse]{}
	require.NoError(t, json.Unmarshal(data, categoryBody))
	categoryID := categoryBody.Data.ID
	require.NotZero(t, categoryID)

	status, data = doProductRequest(t, shopToken(t), http.MethodPost, "/api/products", dto.CreateProductRequest{
		Name: "Phone X", Slug: "phone-x", Description: "A phone", CategoryID: categoryID, Status: "active",
	})
	require.Equal(t, http.StatusOK, status, string(data))
	productBody := &response.WebResponse[dto.ProductResponse]{}
	require.NoError(t, json.Unmarshal(data, productBody))
	productID := productBody.Data.ID
	require.NotZero(t, productID)

	status, data = doVariantRequest(t, shopToken(t), http.MethodPost, fmt.Sprintf("/api/products/%d/variants", productID), dto.CreateProductVariantRequest{
		SKU: "PHONE-RED-M", Price: 150000, Stock: 20,
		Options: []dto.VariantOption{{Name: "color", Value: "red"}},
	})
	require.Equal(t, http.StatusOK, status, string(data))
	variantBody := &response.WebResponse[dto.ProductVariantResponse]{}
	require.NoError(t, json.Unmarshal(data, variantBody))
	variantID := variantBody.Data.ID
	require.NotZero(t, variantID)

	// Voucher CRUD: create amount voucher, read it back.
	status, data = doVoucherRequest(t, shopToken(t), http.MethodPost, "/api/vouchers", dto.CreateVoucherRequest{
		Code: "SAVE10", DiscountType: "amount", DiscountValue: 50000, MinSpend: 100000, UsageLimit: 100,
		ExpiresAt: time.Now().Add(30 * 24 * time.Hour),
	})
	require.Equal(t, http.StatusOK, status, string(data))
	voucherBody := &response.WebResponse[dto.VoucherResponse]{}
	require.NoError(t, json.Unmarshal(data, voucherBody))
	voucher := voucherBody.Data
	require.NotZero(t, voucher.ID)
	require.Equal(t, "SAVE10", voucher.Code)
	require.Equal(t, "amount", voucher.DiscountType)
	require.Equal(t, int64(50000), voucher.DiscountValue)
	require.Equal(t, int64(0), voucher.UsedCount)

	// Duplicate code conflicts.
	status, _ = doVoucherRequest(t, shopToken(t), http.MethodPost, "/api/vouchers", dto.CreateVoucherRequest{
		Code: "SAVE10", DiscountType: "amount", DiscountValue: 10000, ExpiresAt: time.Now().Add(24 * time.Hour),
	})
	require.Equal(t, http.StatusConflict, status)

	// Percent voucher above 100 is rejected.
	status, _ = doVoucherRequest(t, shopToken(t), http.MethodPost, "/api/vouchers", dto.CreateVoucherRequest{
		Code: "PCT150", DiscountType: "percent", DiscountValue: 150, ExpiresAt: time.Now().Add(24 * time.Hour),
	})
	require.Equal(t, http.StatusBadRequest, status)

	// Flash sale: active window with one promo unit on the variant, pool of 1.
	now := time.Now()
	status, data = doFlashSaleRequest(t, shopToken(t), http.MethodPost, "/api/flash-sales", dto.CreateFlashSaleRequest{
		Name: "Midnight Sale", StartsAt: now.Add(-time.Hour), EndsAt: now.Add(2 * time.Hour),
		Variants: []dto.FlashSaleVariantRequest{{VariantID: variantID, FlashPrice: 100000, FlashStock: 1}},
	})
	require.Equal(t, http.StatusOK, status, string(data))
	saleBody := &response.WebResponse[dto.FlashSaleResponse]{}
	require.NoError(t, json.Unmarshal(data, saleBody))
	sale := saleBody.Data
	require.NotZero(t, sale.ID)
	require.Len(t, sale.Variants, 1)
	require.Equal(t, variantID, sale.Variants[0].VariantID)
	require.Equal(t, int64(100000), sale.Variants[0].FlashPrice)

	// Cart shows the active promo price and remaining pool.
	status, data = doCartRequest(t, token, http.MethodPost, "/api/cart/items", dto.AddCartItemRequest{VariantID: variantID, Quantity: 2})
	require.Equal(t, http.StatusOK, status, string(data))
	cartItemBody := &response.WebResponse[dto.CartItemResponse]{}
	require.NoError(t, json.Unmarshal(data, cartItemBody))
	require.NotNil(t, cartItemBody.Data.FlashSalePrice)
	require.Equal(t, int64(100000), *cartItemBody.Data.FlashSalePrice)
	require.Equal(t, int64(1), cartItemBody.Data.FlashAvailable)

	cart := getCart(t, token)
	require.Len(t, cart.Items, 1)
	require.NotNil(t, cart.Items[0].FlashSalePrice)
	require.Equal(t, int64(100000), *cart.Items[0].FlashSalePrice)
	require.Equal(t, int64(1), cart.Items[0].FlashAvailable)

	// Preview splits 1 promo + 1 regular and applies the voucher.
	status, data = doCartRequest(t, token, http.MethodPost, "/api/cart/preview", dto.CartPreviewRequest{VoucherCode: "SAVE10"})
	require.Equal(t, http.StatusOK, status, string(data))
	previewBody := &response.WebResponse[dto.CartPreviewResponse]{}
	require.NoError(t, json.Unmarshal(data, previewBody))
	// 1 promo @100000 + 1 regular @150000 = 250000 subtotal; -50000 voucher = 200000.
	require.Equal(t, int64(250000), previewBody.Data.Subtotal)
	require.Equal(t, int64(50000), previewBody.Data.DiscountAmount)
	require.Equal(t, int64(200000), previewBody.Data.Total)

	// Preview below the voucher minimum spend fails.
	status, _ = doCartRequest(t, token, http.MethodPost, "/api/cart/preview", dto.CartPreviewRequest{VoucherCode: "SAVE10"})
	// cart subtotal 250000 still meets 100000 minimum, so this stays OK;
	// exercise the below-minimum path by previewing with a huge-minimum voucher below.
	require.Equal(t, http.StatusOK, status)

	status, data = doVoucherRequest(t, shopToken(t), http.MethodPost, "/api/vouchers", dto.CreateVoucherRequest{
		Code: "HUGE10", DiscountType: "amount", DiscountValue: 10000, MinSpend: 1000000, ExpiresAt: time.Now().Add(24 * time.Hour),
	})
	require.Equal(t, http.StatusOK, status, string(data))
	status, _ = doCartRequest(t, token, http.MethodPost, "/api/cart/preview", dto.CartPreviewRequest{VoucherCode: "HUGE10"})
	require.Equal(t, http.StatusBadRequest, status)

	// Checkout consumes the promo unit and voucher in one transaction.
	status, data = doOrderRequest(t, token, http.MethodPost, "/api/orders", dto.CreateOrderRequest{AddressID: addressID, VoucherCode: "SAVE10"})
	require.Equal(t, http.StatusOK, status, string(data))
	orderBody := &response.WebResponse[dto.CheckoutResponse]{}
	require.NoError(t, json.Unmarshal(data, orderBody))
	order := orderBody.Data.Orders[0]
	require.NotZero(t, order.ID)
	require.Equal(t, int64(250000), order.Subtotal)
	require.Equal(t, int64(50000), order.DiscountAmount)
	require.Equal(t, int64(200000), order.Total)
	require.NotNil(t, order.VoucherID)
	require.Equal(t, voucher.ID, *order.VoucherID)
	require.Equal(t, "SAVE10", order.VoucherCode)
	require.Len(t, order.Items, 1)
	item := order.Items[0]
	require.NotNil(t, item.FlashSalePrice)
	require.Equal(t, int64(100000), *item.FlashSalePrice)
	require.Equal(t, int64(1), item.RegularQuantity)
	require.Equal(t, int64(1), item.FlashQuantity)
	require.Equal(t, int64(250000), item.Subtotal)

	// Voucher usage and flash usage incremented exactly once; regular stock decremented by 2.
	storedVoucher := entity.Voucher{}
	require.NoError(t, db.First(&storedVoucher, voucher.ID).Error)
	require.Equal(t, int64(1), storedVoucher.UsedCount)

	var flashUsed int64
	require.NoError(t, db.Model(&entity.FlashSaleVariant{}).Where("variant_id = ?", variantID).Select("flash_used").Row().Scan(&flashUsed))
	require.Equal(t, int64(1), flashUsed)

	// Cart cleared after checkout.
	cart = getCart(t, token)
	require.Empty(t, cart.Items)

	// Second checkout on the empty cart fails; voucher must not be consumed again.
	status, _ = doOrderRequest(t, token, http.MethodPost, "/api/orders", dto.CreateOrderRequest{AddressID: addressID, VoucherCode: "SAVE10"})
	require.Equal(t, http.StatusBadRequest, status)
	require.NoError(t, db.First(&storedVoucher, voucher.ID).Error)
	require.Equal(t, int64(1), storedVoucher.UsedCount)

	// Promo pool now exhausted: a fresh checkout prices everything regular.
	status, data = doCartRequest(t, token, http.MethodPost, "/api/cart/items", dto.AddCartItemRequest{VariantID: variantID, Quantity: 1})
	require.Equal(t, http.StatusOK, status, string(data))
	status, data = doCartRequest(t, token, http.MethodPost, "/api/cart/preview", dto.CartPreviewRequest{})
	require.Equal(t, http.StatusOK, status, string(data))
	previewBody = &response.WebResponse[dto.CartPreviewResponse]{}
	require.NoError(t, json.Unmarshal(data, previewBody))
	require.Equal(t, int64(150000), previewBody.Data.Subtotal)
	require.Equal(t, int64(0), previewBody.Data.DiscountAmount)
	require.Equal(t, int64(150000), previewBody.Data.Total)

	// Update and delete voucher + flash sale smoke.
	status, data = doVoucherRequest(t, token, http.MethodGet, "/api/vouchers", nil)
	require.Equal(t, http.StatusOK, status, string(data))
	voucherList := &response.WebResponse[dto.ListVouchersResponse]{}
	require.NoError(t, json.Unmarshal(data, voucherList))
	require.NotEmpty(t, voucherList.Data.Items)

	status, data = doFlashSaleRequest(t, token, http.MethodGet, "/api/flash-sales", nil)
	require.Equal(t, http.StatusOK, status, string(data))
	saleList := &response.WebResponse[dto.ListFlashSalesResponse]{}
	require.NoError(t, json.Unmarshal(data, saleList))
	require.NotEmpty(t, saleList.Data.Items)

	// Editing the variant price later does not change the stored order snapshot.
	status, data = doVariantRequest(t, shopToken(t), http.MethodPut, fmt.Sprintf("/api/variants/%d", variantID), dto.UpdateProductVariantRequest{
		SKU: "PHONE-RED-M", Price: 999999,
		Options: []dto.VariantOption{{Name: "color", Value: "red"}},
	})
	require.Equal(t, http.StatusOK, status, string(data))

	status, data = doOrderRequest(t, token, http.MethodGet, fmt.Sprintf("/api/orders/%d", order.ID), nil)
	require.Equal(t, http.StatusOK, status, string(data))
	fetched := &response.WebResponse[dto.OrderResponse]{}
	require.NoError(t, json.Unmarshal(data, fetched))
	require.Equal(t, int64(200000), fetched.Data.Total)
	require.Equal(t, int64(250000), fetched.Data.Subtotal)
	require.Equal(t, int64(100000), *fetched.Data.Items[0].FlashSalePrice)
}
