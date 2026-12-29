package e2etest

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"testing"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/internal/inbound/http/response"
	"github.com/stretchr/testify/require"
)

func doPaymentRequest(t *testing.T, token, method, path string, body any) (int, []byte) {
	t.Helper()
	return doProductRequest(t, token, method, path, body)
}

func seedPendingOrder(t *testing.T, token string) (dto.OrderResponse, int64) {
	t.Helper()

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
		Images: []string{"https://example.com/phone.jpg"},
	})
	require.Equal(t, http.StatusOK, status, string(data))
	productBody := &response.WebResponse[dto.ProductResponse]{}
	require.NoError(t, json.Unmarshal(data, productBody))

	status, data = doVariantRequest(t, shopToken(t), http.MethodPost, fmt.Sprintf("/api/products/%d/variants", productBody.Data.ID), dto.CreateProductVariantRequest{
		SKU: "PHONE-RED-M", Price: 150000, Stock: 5,
		Options: []dto.VariantOption{{Name: "color", Value: "red"}},
	})
	require.Equal(t, http.StatusOK, status, string(data))
	variantBody := &response.WebResponse[dto.ProductVariantResponse]{}
	require.NoError(t, json.Unmarshal(data, variantBody))

	status, data = doCartRequest(t, token, http.MethodPost, "/api/cart/items", dto.AddCartItemRequest{VariantID: variantBody.Data.ID, Quantity: 2})
	require.Equal(t, http.StatusOK, status, string(data))

	status, data = doOrderRequest(t, token, http.MethodPost, "/api/orders", dto.CreateOrderRequest{AddressID: addressID})
	require.Equal(t, http.StatusOK, status, string(data))
	orderBody := &response.WebResponse[dto.CheckoutResponse]{}
	require.NoError(t, json.Unmarshal(data, orderBody))
	require.Equal(t, "pending_payment", orderBody.Data.Orders[0].Status)
	require.Equal(t, int64(324000), orderBody.Data.Total)

	return orderBody.Data.Orders[0], addressID
}

func getOrder(t *testing.T, token string, orderID int64) dto.OrderResponse {
	t.Helper()
	status, data := doOrderRequest(t, token, http.MethodGet, fmt.Sprintf("/api/orders/%d", orderID), nil)
	require.Equal(t, http.StatusOK, status, string(data))
	body := &response.WebResponse[dto.OrderResponse]{}
	require.NoError(t, json.Unmarshal(data, body))
	return body.Data
}

func TestPaymentFlow(t *testing.T) {
	ClearAll()

	token := registerAndLoginDefaultUser(t)
	order, _ := seedPendingOrder(t, token)

	// Pay creates a pending payment with a token and a confirm URL.
	status, data := doPaymentRequest(t, token, http.MethodPost, fmt.Sprintf("/api/orders/%d/pay", order.ID), dto.CreatePaymentRequest{Method: "mock_card"})
	require.Equal(t, http.StatusOK, status, string(data))
	paymentBody := &response.WebResponse[dto.PaymentResponse]{}
	require.NoError(t, json.Unmarshal(data, paymentBody))
	payment := paymentBody.Data
	require.NotZero(t, payment.ID)
	require.Equal(t, order.Checkout.ID, payment.CheckoutID)
	require.Equal(t, "pending", payment.Status)
	require.Equal(t, int64(324000), payment.Amount)
	require.NotEmpty(t, payment.Token)
	require.Contains(t, payment.PaymentURL, fmt.Sprintf("/api/payments/%d/confirm?token=%s", payment.ID, payment.Token))

	// Paying again returns the same pending payment (one payment per order).
	status, data = doPaymentRequest(t, token, http.MethodPost, fmt.Sprintf("/api/orders/%d/pay", order.ID), dto.CreatePaymentRequest{Method: "mock_card"})
	require.Equal(t, http.StatusOK, status, string(data))
	secondBody := &response.WebResponse[dto.PaymentResponse]{}
	require.NoError(t, json.Unmarshal(data, secondBody))
	require.Equal(t, payment.ID, secondBody.Data.ID)
	require.Equal(t, payment.Token, secondBody.Data.Token)

	var paymentCount int64
	require.NoError(t, db.Model(&entity.Payment{}).Where("checkout_id = ?", order.Checkout.ID).Count(&paymentCount).Error)
	require.Equal(t, int64(1), paymentCount)

	// Confirm without the token and with a wrong token both fail; order stays pending.
	confirmPath := fmt.Sprintf("/api/payments/%d/confirm", payment.ID)
	status, _ = doPaymentRequest(t, token, http.MethodPost, confirmPath, nil)
	require.Equal(t, http.StatusUnauthorized, status)
	status, _ = doPaymentRequest(t, token, http.MethodPost, confirmPath+"?token=wrong", nil)
	require.Equal(t, http.StatusUnauthorized, status)
	require.Equal(t, "pending_payment", getOrder(t, token, order.ID).Status)

	// Correct confirm flips payment and order to paid in one transaction, with no bearer token and no token echoed back.
	confirmPath += "?token=" + url.QueryEscape(payment.Token)
	status, data = doPaymentRequest(t, "", http.MethodPost, confirmPath, nil)
	require.Equal(t, http.StatusOK, status, string(data))
	confirmed := &response.WebResponse[dto.PaymentResponse]{}
	require.NoError(t, json.Unmarshal(data, confirmed))
	require.Equal(t, "paid", confirmed.Data.Status)
	require.Empty(t, confirmed.Data.Token)
	require.NotNil(t, confirmed.Data.PaidAt)
	require.Equal(t, "paid", getOrder(t, token, order.ID).Status)

	// Second confirm is idempotent: still one paid payment, order still paid.
	status, data = doPaymentRequest(t, "", http.MethodPost, confirmPath, nil)
	require.Equal(t, http.StatusOK, status, string(data))
	replayed := &response.WebResponse[dto.PaymentResponse]{}
	require.NoError(t, json.Unmarshal(data, replayed))
	require.Equal(t, "paid", replayed.Data.Status)
	require.Equal(t, "paid", getOrder(t, token, order.ID).Status)
	require.NoError(t, db.Model(&entity.Payment{}).Where("checkout_id = ?", order.Checkout.ID).Count(&paymentCount).Error)
	require.Equal(t, int64(1), paymentCount)

	// A paid order cannot be paid again.
	status, _ = doPaymentRequest(t, token, http.MethodPost, fmt.Sprintf("/api/orders/%d/pay", order.ID), dto.CreatePaymentRequest{Method: "mock_card"})
	require.Equal(t, http.StatusConflict, status)
}

func TestPaymentConfirmCancelledOrderIsRefunded(t *testing.T) {
	ClearAll()

	token := registerAndLoginDefaultUser(t)
	order, _ := seedPendingOrder(t, token)

	status, data := doPaymentRequest(t, token, http.MethodPost, fmt.Sprintf("/api/orders/%d/pay", order.ID), dto.CreatePaymentRequest{Method: "mock_card"})
	require.Equal(t, http.StatusOK, status, string(data))
	paymentBody := &response.WebResponse[dto.PaymentResponse]{}
	require.NoError(t, json.Unmarshal(data, paymentBody))
	payment := paymentBody.Data
	require.Equal(t, "pending", payment.Status)

	// Cancel the order directly (no cancel endpoint in MVP); confirming must refund the payment and leave the order cancelled.
	require.NoError(t, db.Model(&entity.Order{}).Where("id = ?", order.ID).Update("status", entity.OrderStatusCancelled).Error)

	confirmPath := fmt.Sprintf("/api/payments/%d/confirm?token=%s", payment.ID, url.QueryEscape(payment.Token))
	status, data = doPaymentRequest(t, "", http.MethodPost, confirmPath, nil)
	require.Equal(t, http.StatusOK, status, string(data))
	confirmed := &response.WebResponse[dto.PaymentResponse]{}
	require.NoError(t, json.Unmarshal(data, confirmed))
	require.Equal(t, "refunded", confirmed.Data.Status)
	require.Empty(t, confirmed.Data.Token)

	stored := entity.Order{}
	require.NoError(t, db.First(&stored, order.ID).Error)
	require.Equal(t, entity.OrderStatusCancelled, stored.Status)

	var storedPayment entity.Payment
	require.NoError(t, db.First(&storedPayment, payment.ID).Error)
	require.Equal(t, entity.PaymentStatusRefunded, storedPayment.Status)

	require.Equal(t, "late_payment", getOrder(t, token, order.ID).Refund.Reason)
	require.Equal(t, order.Total, getOrder(t, token, order.ID).Refund.Amount)

	// Replay gives the same answer and no second refund.
	status, data = doPaymentRequest(t, "", http.MethodPost, confirmPath, nil)
	require.Equal(t, http.StatusOK, status, string(data))
	replayed := &response.WebResponse[dto.PaymentResponse]{}
	require.NoError(t, json.Unmarshal(data, replayed))
	require.Equal(t, "refunded", replayed.Data.Status)
}

func TestPaymentAccessControl(t *testing.T) {
	ClearAll()

	ownerToken := registerAndLoginDefaultUser(t)
	order, _ := seedPendingOrder(t, ownerToken)

	status, data := doPaymentRequest(t, ownerToken, http.MethodPost, fmt.Sprintf("/api/orders/%d/pay", order.ID), dto.CreatePaymentRequest{Method: "mock_card"})
	require.Equal(t, http.StatusOK, status, string(data))

	registerUser(t, "bob", defaultUserPassword, "Bob")
	otherToken := loginUser(t, "bob", defaultUserPassword)

	// Another user cannot pay the owner's order.
	status, _ = doPaymentRequest(t, otherToken, http.MethodPost, fmt.Sprintf("/api/orders/%d/pay", order.ID), dto.CreatePaymentRequest{Method: "mock_card"})
	require.Equal(t, http.StatusNotFound, status)

	// Unknown order and unknown payment are 404.
	status, _ = doPaymentRequest(t, ownerToken, http.MethodPost, "/api/orders/999999999/pay", dto.CreatePaymentRequest{Method: "mock_card"})
	require.Equal(t, http.StatusNotFound, status)
	status, _ = doPaymentRequest(t, ownerToken, http.MethodPost, "/api/payments/999999999/confirm?token=x", nil)
	require.Equal(t, http.StatusNotFound, status)

	// Pay requires auth.
	status, _ = doPaymentRequest(t, "", http.MethodPost, fmt.Sprintf("/api/orders/%d/pay", order.ID), dto.CreatePaymentRequest{Method: "mock_card"})
	require.Equal(t, http.StatusUnauthorized, status)
}
