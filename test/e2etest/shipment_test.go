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

func doShipmentRequest(t *testing.T, token, method, path string, body any) (int, []byte) {
	t.Helper()
	return doProductRequest(t, token, method, path, body)
}

func seedPaidOrder(t *testing.T, token string) dto.OrderResponse {
	t.Helper()

	order, _ := seedPendingOrder(t, token)

	status, data := doPaymentRequest(t, token, http.MethodPost, fmt.Sprintf("/api/orders/%d/pay", order.ID), dto.CreatePaymentRequest{Method: "mock_card"})
	require.Equal(t, http.StatusOK, status, string(data))
	paymentBody := &response.WebResponse[dto.PaymentResponse]{}
	require.NoError(t, json.Unmarshal(data, paymentBody))
	payment := paymentBody.Data

	confirmPath := fmt.Sprintf("/api/payments/%d/confirm?token=%s", payment.ID, url.QueryEscape(payment.Token))
	status, data = doPaymentRequest(t, "", http.MethodPost, confirmPath, nil)
	require.Equal(t, http.StatusOK, status, string(data))
	require.Equal(t, "paid", getOrder(t, token, order.ID).Status)

	return getOrder(t, token, order.ID)
}

func TestShipmentFlow(t *testing.T) {
	ClearAll()

	token := registerAndLoginDefaultUser(t)
	order := seedPaidOrder(t, token)

	// Ship creates one shipped shipment with courier/service/tracking and flips the order.
	status, data := doShipmentRequest(t, shopToken(t), http.MethodPost, fmt.Sprintf("/api/orders/%d/shipments", order.ID), dto.CreateShipmentRequest{Courier: "jne", Service: "REG", TrackingNumber: "TRK-1"})
	require.Equal(t, http.StatusOK, status, string(data))
	shipmentBody := &response.WebResponse[dto.ShipmentResponse]{}
	require.NoError(t, json.Unmarshal(data, shipmentBody))
	shipment := shipmentBody.Data
	require.NotZero(t, shipment.ID)
	require.Equal(t, order.ID, shipment.OrderID)
	require.Equal(t, "jne", shipment.Courier)
	require.Equal(t, "REG", shipment.Service)
	require.Equal(t, "TRK-1", shipment.TrackingNumber)
	require.Equal(t, "shipped", shipment.Status)
	require.NotNil(t, shipment.ShippedAt)
	require.Nil(t, shipment.DeliveredAt)
	require.Equal(t, "shipped", getOrder(t, token, order.ID).Status)

	storedShipment := entity.Shipment{}
	require.NoError(t, db.First(&storedShipment, shipment.ID).Error)
	require.Equal(t, entity.ShipmentStatusShipped, storedShipment.Status)
	require.NotNil(t, storedShipment.ShippedAt)

	// Second ship attempt is a conflict; still one shipment row.
	status, _ = doShipmentRequest(t, shopToken(t), http.MethodPost, fmt.Sprintf("/api/orders/%d/shipments", order.ID), dto.CreateShipmentRequest{Courier: "jne", TrackingNumber: "TRK-2"})
	require.Equal(t, http.StatusConflict, status)
	var shipmentCount int64
	require.NoError(t, db.Model(&entity.Shipment{}).Where("order_id = ?", order.ID).Count(&shipmentCount).Error)
	require.Equal(t, int64(1), shipmentCount)

	// Buyer reads the shipment by order.
	status, data = doShipmentRequest(t, token, http.MethodGet, fmt.Sprintf("/api/orders/%d/shipment", order.ID), nil)
	require.Equal(t, http.StatusOK, status, string(data))
	gotBody := &response.WebResponse[dto.ShipmentResponse]{}
	require.NoError(t, json.Unmarshal(data, gotBody))
	require.Equal(t, shipment.ID, gotBody.Data.ID)
	require.Equal(t, "TRK-1", gotBody.Data.TrackingNumber)

	// Complete flips shipment to delivered and order to completed.
	status, data = doShipmentRequest(t, token, http.MethodPost, fmt.Sprintf("/api/orders/%d/complete", order.ID), nil)
	require.Equal(t, http.StatusOK, status, string(data))
	completedBody := &response.WebResponse[dto.ShipmentResponse]{}
	require.NoError(t, json.Unmarshal(data, completedBody))
	require.Equal(t, "delivered", completedBody.Data.Status)
	require.NotNil(t, completedBody.Data.DeliveredAt)
	require.Equal(t, "completed", getOrder(t, token, order.ID).Status)

	require.NoError(t, db.First(&storedShipment, shipment.ID).Error)
	require.Equal(t, entity.ShipmentStatusDelivered, storedShipment.Status)
	require.NotNil(t, storedShipment.DeliveredAt)

	// Second complete is an idempotent no-op.
	status, data = doShipmentRequest(t, token, http.MethodPost, fmt.Sprintf("/api/orders/%d/complete", order.ID), nil)
	require.Equal(t, http.StatusOK, status, string(data))
	replayed := &response.WebResponse[dto.ShipmentResponse]{}
	require.NoError(t, json.Unmarshal(data, replayed))
	require.Equal(t, "delivered", replayed.Data.Status)
	require.Equal(t, "completed", getOrder(t, token, order.ID).Status)

	// A completed order cannot be shipped again.
	status, _ = doShipmentRequest(t, shopToken(t), http.MethodPost, fmt.Sprintf("/api/orders/%d/shipments", order.ID), dto.CreateShipmentRequest{Courier: "jne", TrackingNumber: "TRK-3"})
	require.Equal(t, http.StatusConflict, status)
	require.NoError(t, db.Model(&entity.Shipment{}).Where("order_id = ?", order.ID).Count(&shipmentCount).Error)
	require.Equal(t, int64(1), shipmentCount)
}

func TestShipmentRejectsWrongStates(t *testing.T) {
	ClearAll()

	token := registerAndLoginDefaultUser(t)
	order, _ := seedPendingOrder(t, token)

	// A pending_payment order cannot be shipped or completed.
	status, _ := doShipmentRequest(t, shopToken(t), http.MethodPost, fmt.Sprintf("/api/orders/%d/shipments", order.ID), dto.CreateShipmentRequest{Courier: "jne", TrackingNumber: "TRK-1"})
	require.Equal(t, http.StatusConflict, status)
	require.Equal(t, "pending_payment", getOrder(t, token, order.ID).Status)

	status, _ = doShipmentRequest(t, token, http.MethodPost, fmt.Sprintf("/api/orders/%d/complete", order.ID), nil)
	require.Equal(t, http.StatusNotFound, status)

	// No shipment exists yet for the order.
	status, data := doShipmentRequest(t, token, http.MethodGet, fmt.Sprintf("/api/orders/%d/shipment", order.ID), nil)
	require.Equal(t, http.StatusOK, status, string(data))
	require.Less(t, status, http.StatusInternalServerError)
	noShipment := &response.WebResponse[dto.ShipmentResponse]{}
	require.NoError(t, json.Unmarshal(data, noShipment))
	require.Equal(t, order.ID, noShipment.Data.OrderID)
	require.Zero(t, noShipment.Data.ID)

	var shipmentCount int64
	require.NoError(t, db.Model(&entity.Shipment{}).Where("order_id = ?", order.ID).Count(&shipmentCount).Error)
	require.Equal(t, int64(0), shipmentCount)
}

func TestShipmentRejectsPaidAndCancelledOrders(t *testing.T) {
	ClearAll()

	token := registerAndLoginDefaultUser(t)
	paidOrder := seedPaidOrder(t, token)

	// A paid order cannot be completed before it ships (no shipment yet).
	status, _ := doShipmentRequest(t, token, http.MethodPost, fmt.Sprintf("/api/orders/%d/complete", paidOrder.ID), nil)
	require.Equal(t, http.StatusNotFound, status)
	require.Equal(t, "paid", getOrder(t, token, paidOrder.ID).Status)

	// A cancelled order cannot be shipped.
	require.NoError(t, db.Model(&entity.Order{}).Where("id = ?", paidOrder.ID).Update("status", entity.OrderStatusCancelled).Error)
	status, _ = doShipmentRequest(t, shopToken(t), http.MethodPost, fmt.Sprintf("/api/orders/%d/shipments", paidOrder.ID), dto.CreateShipmentRequest{Courier: "jne", TrackingNumber: "TRK-1"})
	require.Equal(t, http.StatusConflict, status)
	var cancelledShipments int64
	require.NoError(t, db.Model(&entity.Shipment{}).Where("order_id = ?", paidOrder.ID).Count(&cancelledShipments).Error)
	require.Equal(t, int64(0), cancelledShipments)
}

func TestShipmentAccessControl(t *testing.T) {
	ClearAll()

	ownerToken := registerAndLoginDefaultUser(t)
	order := seedPaidOrder(t, ownerToken)

	status, data := doShipmentRequest(t, shopToken(t), http.MethodPost, fmt.Sprintf("/api/orders/%d/shipments", order.ID), dto.CreateShipmentRequest{Courier: "jne", TrackingNumber: "TRK-1"})
	require.Equal(t, http.StatusOK, status, string(data))

	registerUser(t, "bob", defaultUserPassword, "Bob")
	otherToken := loginUser(t, "bob", defaultUserPassword)

	// Another user cannot read or complete the owner's shipment.
	status, _ = doShipmentRequest(t, otherToken, http.MethodGet, fmt.Sprintf("/api/orders/%d/shipment", order.ID), nil)
	require.Equal(t, http.StatusNotFound, status)
	status, _ = doShipmentRequest(t, otherToken, http.MethodPost, fmt.Sprintf("/api/orders/%d/complete", order.ID), nil)
	require.Equal(t, http.StatusNotFound, status)

	// Unknown order is 404 for ship, complete, and read.
	status, _ = doShipmentRequest(t, shopToken(t), http.MethodPost, "/api/orders/999999999/shipments", dto.CreateShipmentRequest{Courier: "jne", TrackingNumber: "TRK-1"})
	require.Equal(t, http.StatusNotFound, status)
	status, _ = doShipmentRequest(t, ownerToken, http.MethodPost, "/api/orders/999999999/complete", nil)
	require.Equal(t, http.StatusNotFound, status)
	status, _ = doShipmentRequest(t, ownerToken, http.MethodGet, "/api/orders/999999999/shipment", nil)
	require.Equal(t, http.StatusNotFound, status)

	// Shipping endpoints require auth.
	status, _ = doShipmentRequest(t, "", http.MethodPost, fmt.Sprintf("/api/orders/%d/shipments", order.ID), dto.CreateShipmentRequest{Courier: "jne", TrackingNumber: "TRK-9"})
	require.Equal(t, http.StatusUnauthorized, status)
	status, _ = doShipmentRequest(t, "", http.MethodPost, fmt.Sprintf("/api/orders/%d/complete", order.ID), nil)
	require.Equal(t, http.StatusUnauthorized, status)
	status, _ = doShipmentRequest(t, "", http.MethodGet, fmt.Sprintf("/api/orders/%d/shipment", order.ID), nil)
	require.Equal(t, http.StatusUnauthorized, status)
}
