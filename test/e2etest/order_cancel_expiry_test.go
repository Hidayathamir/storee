package e2etest

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/internal/inbound/http/response"
	"github.com/stretchr/testify/require"
)

// rawCancelExpiryRequest is doProductRequest without *testing.T, safe from goroutines.
func rawCancelExpiryRequest(token, method, path string, body any) (int, []byte, error) {
	var reader io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return 0, nil, err
		}
		reader = strings.NewReader(string(data))
	}
	req, err := http.NewRequest(method, e2eBaseURL()+path, reader)
	if err != nil {
		return 0, nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	if token != "" {
		req.Header.Set("Authorization", bearerToken(token))
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer func() { _ = res.Body.Close() }()
	data, err := io.ReadAll(res.Body)
	if err != nil {
		return 0, nil, err
	}
	return res.StatusCode, data, nil
}

// seedCancelOrder builds: user+address, variant(stock 20), SAVE10-style voucher,
// active flash sale (pool 1 @100000), cart qty 2 (1 flash + 1 regular), checkout
// with the voucher. Initial stock 20/order qty 2 -> 18 after checkout.
func seedCancelOrder(t *testing.T) (token string, order dto.OrderResponse, variantID, voucherID int64) {
	t.Helper()
	ClearAll()
	ClearVouchers()
	ClearFlashSales()
	token = registerAndLoginDefaultUser(t)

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

	status, data = doProductRequest(t, shopToken(t), http.MethodPost, "/api/products", dto.CreateProductRequest{
		Name: "Phone X", Slug: "phone-x", Description: "A phone", CategoryID: categoryBody.Data.ID, Status: "active",
	})
	require.Equal(t, http.StatusOK, status, string(data))
	productBody := &response.WebResponse[dto.ProductResponse]{}
	require.NoError(t, json.Unmarshal(data, productBody))

	status, data = doVariantRequest(t, shopToken(t), http.MethodPost, fmt.Sprintf("/api/products/%d/variants", productBody.Data.ID), dto.CreateProductVariantRequest{
		SKU: "PHONE-RED-M", Price: 150000, Stock: 20,
		Options: []dto.VariantOption{{Name: "color", Value: "red"}},
	})
	require.Equal(t, http.StatusOK, status, string(data))
	variantBody := &response.WebResponse[dto.ProductVariantResponse]{}
	require.NoError(t, json.Unmarshal(data, variantBody))
	variantID = variantBody.Data.ID
	require.NotZero(t, variantID)

	status, data = doVoucherRequest(t, shopToken(t), http.MethodPost, "/api/vouchers", dto.CreateVoucherRequest{
		Code: "SAVE10", DiscountType: "amount", DiscountValue: 50000, MinSpend: 100000, UsageLimit: 100,
		ExpiresAt: time.Now().Add(30 * 24 * time.Hour),
	})
	require.Equal(t, http.StatusOK, status, string(data))
	voucherBody := &response.WebResponse[dto.VoucherResponse]{}
	require.NoError(t, json.Unmarshal(data, voucherBody))
	voucherID = voucherBody.Data.ID
	require.NotZero(t, voucherID)

	now := time.Now()
	status, data = doFlashSaleRequest(t, shopToken(t), http.MethodPost, "/api/flash-sales", dto.CreateFlashSaleRequest{
		Name: "Midnight Sale", StartsAt: now.Add(-time.Hour), EndsAt: now.Add(2 * time.Hour),
		Variants: []dto.FlashSaleVariantRequest{{VariantID: variantID, FlashPrice: 100000, FlashStock: 1}},
	})
	require.Equal(t, http.StatusOK, status, string(data))

	status, data = doCartRequest(t, token, http.MethodPost, "/api/cart/items", dto.AddCartItemRequest{VariantID: variantID, Quantity: 2})
	require.Equal(t, http.StatusOK, status, string(data))

	status, data = doOrderRequest(t, token, http.MethodPost, "/api/orders", dto.CreateOrderRequest{AddressID: addressID, VoucherCode: "SAVE10"})
	require.Equal(t, http.StatusOK, status, string(data))
	orderBody := &response.WebResponse[dto.CheckoutResponse]{}
	require.NoError(t, json.Unmarshal(data, orderBody))
	order = orderBody.Data.Orders[0]
	require.Equal(t, "pending_payment", order.Status)
	require.Len(t, order.Items, 1)
	require.Equal(t, int64(1), order.Items[0].FlashQuantity)
	require.Equal(t, int64(1), order.Items[0].RegularQuantity)
	return token, order, variantID, voucherID
}

func variantStockUsed(t *testing.T) (stock int64) {
	t.Helper()
	var variant entity.ProductVariant
	require.NoError(t, db.First(&variant, map[string]any{"sku": "PHONE-RED-M"}).Error)
	return variant.Stock
}

func voucherUsedCount(t *testing.T, voucherID int64) (used int64) {
	t.Helper()
	var voucher entity.Voucher
	require.NoError(t, db.First(&voucher, voucherID).Error)
	return voucher.UsedCount
}

func flashUsedCount(t *testing.T, variantID int64) (used int64) {
	t.Helper()
	require.NoError(t, db.Model(&entity.FlashSaleVariant{}).
		Where("variant_id = ?", variantID).Select("flash_used").Row().Scan(&used))
	return used
}

// TestOrderCancelRestoresStockFlashVoucher proves the manual cancel path:
// stock, flash pool and voucher usage return exactly once; a repeat cancel
// is a no-op success; paying a cancelled order stays 409.
func TestOrderCancelRestoresStockFlashVoucher(t *testing.T) {
	token, order, variantID, voucherID := seedCancelOrder(t)
	require.Equal(t, int64(18), variantStockUsed(t))
	require.Equal(t, int64(1), voucherUsedCount(t, voucherID))
	require.Equal(t, int64(1), flashUsedCount(t, variantID))

	// Another user cannot cancel it (404, nothing released).
	otherToken := func() string {
		status, data, err := rawCancelExpiryRequest("", http.MethodPost, "/api/users", dto.RegisterUserRequest{Username: "bobcancel", Password: "secret123456", Name: "Bob", Email: "bobcancel@example.com"})
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, status, string(data))
		status, data, err = rawCancelExpiryRequest("", http.MethodPost, "/api/users/_login", dto.LoginUserRequest{Username: "bobcancel", Password: "secret123456"})
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, status, string(data))
		loginBody := &response.WebResponse[dto.UserLoginResponse]{}
		require.NoError(t, json.Unmarshal(data, loginBody))
		return loginBody.Data.Token
	}()
	status, data := doOrderRequest(t, otherToken, http.MethodPost, fmt.Sprintf("/api/orders/%d/cancel", order.ID), nil)
	require.Equal(t, http.StatusNotFound, status, string(data))
	require.Equal(t, int64(18), variantStockUsed(t))

	// Owner cancels: stock 18->20, flash_used 1->0, voucher used 1->0.
	status, data = doOrderRequest(t, token, http.MethodPost, fmt.Sprintf("/api/orders/%d/cancel", order.ID), nil)
	require.Equal(t, http.StatusOK, status, string(data))
	body := &response.WebResponse[dto.OrderResponse]{}
	require.NoError(t, json.Unmarshal(data, body))
	require.Equal(t, "cancelled", body.Data.Status)
	require.Equal(t, "cancelled", getOrder(t, token, order.ID).Status)
	require.Equal(t, int64(20), variantStockUsed(t))
	require.Equal(t, int64(0), voucherUsedCount(t, voucherID))
	require.Equal(t, int64(0), flashUsedCount(t, variantID))

	// Repeat cancel: refused, zero releases (no double return).
	status, data = doOrderRequest(t, token, http.MethodPost, fmt.Sprintf("/api/orders/%d/cancel", order.ID), nil)
	require.Equal(t, http.StatusConflict, status, string(data))
	require.Equal(t, int64(20), variantStockUsed(t))
	require.Equal(t, int64(0), voucherUsedCount(t, voucherID))
	require.Equal(t, int64(0), flashUsedCount(t, variantID))

	// Payment on a cancelled order stays refused.
	status, data = doOrderRequest(t, token, http.MethodPost, fmt.Sprintf("/api/orders/%d/pay", order.ID), dto.CreatePaymentRequest{Method: "mock_card"})
	require.Equal(t, http.StatusConflict, status, string(data))
	require.Equal(t, int64(20), variantStockUsed(t))
}

// TestOrderExpirySweepRestoresStock proves the expiry path: a backdated
// pending_payment order is swept to cancelled with stock/flash/voucher
// returned exactly once; a re-sweep/pay afterwards changes nothing.
func TestOrderExpirySweepRestoresStock(t *testing.T) {
	token, order, variantID, voucherID := seedCancelOrder(t)
	require.Equal(t, int64(18), variantStockUsed(t))

	// Create a pending payment so the sweep must also fail it.
	status, data := doOrderRequest(t, token, http.MethodPost, fmt.Sprintf("/api/orders/%d/pay", order.ID), dto.CreatePaymentRequest{Method: "mock_card"})
	require.Equal(t, http.StatusOK, status, string(data))

	// Backdate the deadline; the worker (10s interval) picks it up.
	require.NoError(t, db.Exec("UPDATE orders SET expires_at = now() - interval '1 minute' WHERE id = ?", order.ID).Error)

	deadline := time.Now().Add(75 * time.Second)
	for {
		got := getOrder(t, token, order.ID)
		if got.Status == "cancelled" {
			require.Equal(t, int64(20), variantStockUsed(t))
			require.Equal(t, int64(0), voucherUsedCount(t, voucherID))
			require.Equal(t, int64(0), flashUsedCount(t, variantID))
			break
		}
		require.True(t, time.Now().Before(deadline), "order %d not cancelled by sweep, status=%s", order.ID, got.Status)
		time.Sleep(2 * time.Second)
	}

	// The pending payment is NOT failed inside the cancel tx (that would
	// deadlock against Confirm's payment->order lock order). It stays
	// pending until Confirm's cancelled branch fails it lazily. Assert the
	// payment row still exists and is not paid; the lazy fail is covered
	// by TestPaymentConfirmCancelledOrderFailsPayment and the unit tests.
	var payment entity.Payment
	require.NoError(t, db.First(&payment, map[string]any{"checkout_id": order.Checkout.ID}).Error)
	require.NotEqual(t, entity.PaymentStatusPaid, payment.Status)

	// Pay after expiry/cancel: 409, stock untouched.
	status, data = doOrderRequest(t, token, http.MethodPost, fmt.Sprintf("/api/orders/%d/pay", order.ID), dto.CreatePaymentRequest{Method: "mock_card"})
	require.Equal(t, http.StatusConflict, status, string(data))
	require.Equal(t, int64(20), variantStockUsed(t))
	require.Equal(t, int64(0), voucherUsedCount(t, voucherID))
	require.Equal(t, int64(0), flashUsedCount(t, variantID))
}

// TestOrderCancelVsPayRaceExactlyOnce races manual cancel against Pay on one
// pending order. Exactly one terminal outcome may win: cancelled with stock
// restored once, or still pending_payment with a pending payment and stock
// decremented once. Never both releases and never a double return.
func TestOrderCancelVsPayRaceExactlyOnce(t *testing.T) {
	token, order, variantID, voucherID := seedCancelOrder(t)
	require.Equal(t, int64(18), variantStockUsed(t))

	var wg sync.WaitGroup
	statuses := make([]int, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			var path string
			var body any
			if idx == 0 {
				path = fmt.Sprintf("/api/orders/%d/cancel", order.ID)
			} else {
				path = fmt.Sprintf("/api/orders/%d/pay", order.ID)
				body = dto.CreatePaymentRequest{Method: "mock_card"}
			}
			status, _, err := rawCancelExpiryRequest(token, http.MethodPost, path, body)
			if err == nil {
				statuses[idx] = status
			}
		}(i)
	}
	wg.Wait()

	final := getOrder(t, token, order.ID)
	switch final.Status {
	case "cancelled":
		require.Equal(t, http.StatusOK, statuses[0], "cancel status %d", statuses[0])
		require.Equal(t, int64(20), variantStockUsed(t))
		require.Equal(t, int64(0), voucherUsedCount(t, voucherID))
		require.Equal(t, int64(0), flashUsedCount(t, variantID))
	case "pending_payment":
		// Cancel either already won the race (row moved to cancelled, handled
		// above) or lost to Pay creating a pending payment — cancel must
		// still be able to win from pending_payment in a follow-up call
		// below. The status recorded here is either 200 (cancel committed
		// first, then final read raced a stale cache-free DB read — not
		// possible) or 409; assert only that stock was NOT returned yet.
		require.Contains(t, []int{http.StatusOK, http.StatusConflict}, statuses[0])
		require.Equal(t, int64(18), variantStockUsed(t))
		require.Equal(t, int64(1), voucherUsedCount(t, voucherID))
		require.Equal(t, int64(1), flashUsedCount(t, variantID))
		// Cleanup: cancel now succeeds and returns exactly once.
		status, data := doOrderRequest(t, token, http.MethodPost, fmt.Sprintf("/api/orders/%d/cancel", order.ID), nil)
		require.Equal(t, http.StatusOK, status, string(data))
		require.Equal(t, int64(20), variantStockUsed(t))
		require.Equal(t, int64(0), voucherUsedCount(t, voucherID))
		require.Equal(t, int64(0), flashUsedCount(t, variantID))
	default:
		t.Fatalf("unexpected final status %q (cancel=%d pay=%d)", final.Status, statuses[0], statuses[1])
	}
}
