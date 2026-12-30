package e2etest

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/inbound/http/response"
	"github.com/stretchr/testify/require"
)

func (s twoShops) pay(t *testing.T, orderID int64) {
	t.Helper()
	pay(t, s.buyer, orderID)
}

func pay(t *testing.T, token string, orderID int64) {
	t.Helper()
	status, data := doPaymentRequest(t, token, http.MethodPost, fmt.Sprintf("/api/orders/%d/pay", orderID), dto.CreatePaymentRequest{Method: "mock_card"})
	require.Equal(t, http.StatusOK, status, string(data))
	payment := response.WebResponse[dto.PaymentResponse]{}
	require.NoError(t, json.Unmarshal(data, &payment))
	requireStatus(t, http.StatusOK, token, http.MethodPost, payment.Data.PaymentURL, nil)
}

// ship buys at both shops, pays, and ships the lamp order.
func (s twoShops) ship(t *testing.T, voucher string) (lamp, mug dto.OrderResponse) {
	t.Helper()
	_, lamp, mug = s.checkout(t, voucher)
	s.pay(t, lamp.ID)
	requireStatus(t, http.StatusOK, s.owner, http.MethodPost, fmt.Sprintf("/api/orders/%d/shipments", lamp.ID), dto.CreateShipmentRequest{Courier: "JNE", TrackingNumber: "T1"})
	return lamp, mug
}

func passDeadline(t *testing.T, orderID int64) {
	t.Helper()
	require.NoError(t, db.Exec("update orders set expires_at = now() - interval '1 minute' where id = ?", orderID).Error)
}

func requireOrderStatusSoon(t *testing.T, token string, orderID int64, want string) dto.OrderResponse {
	t.Helper()
	require.Eventually(t, func() bool { return getOrder(t, token, orderID).Status == want }, 75*time.Second, 2*time.Second, "order %d must become %s", orderID, want)
	return getOrder(t, token, orderID)
}

func balanceOf(t *testing.T, token string) dto.SellerBalanceResponse {
	t.Helper()
	status, data := doOrderRequest(t, token, http.MethodGet, "/api/orders/_balance", nil)
	require.Equal(t, http.StatusOK, status, string(data))
	body := response.WebResponse[dto.SellerBalanceResponse]{}
	require.NoError(t, json.Unmarshal(data, &body))
	return body.Data
}

func requireNotified(t *testing.T, token string, types ...string) {
	t.Helper()
	require.Eventually(t, func() bool {
		status, data := doOrderRequest(t, token, http.MethodGet, "/api/notifications?limit=100", nil)
		if status != http.StatusOK {
			return false
		}
		list := response.WebResponse[dto.ListNotificationsResponse]{}
		if json.Unmarshal(data, &list) != nil {
			return false
		}
		got := map[string]bool{}
		for _, item := range list.Data.Items {
			got[item.Type] = true
		}
		for _, want := range types {
			if !got[want] {
				return false
			}
		}
		return true
	}, 60*time.Second, 2*time.Second, "want notifications %v", types)
}

// TestBuyerCancelsPaidOrder cancels one of two paid orders before it ships. The other one goes on.
func TestBuyerCancelsPaidOrder(t *testing.T) {
	s := seedTwoShops(t)
	_, lamp, mug := s.checkout(t, "")
	s.pay(t, lamp.ID)
	cancel := func(token string, id int64, want int) {
		t.Helper()
		requireStatus(t, want, token, http.MethodPost, fmt.Sprintf("/api/orders/%d/cancel", id), nil)
	}
	cancel(s.owner, lamp.ID, http.StatusNotFound)
	cancel(s.buyer, lamp.ID, http.StatusOK)
	cancel(s.buyer, lamp.ID, http.StatusConflict)

	got := getOrder(t, s.buyer, lamp.ID)
	require.Equal(t, "cancelled", got.Status)
	require.Equal(t, "buyer_cancelled", got.Refund.Reason)
	require.Equal(t, lamp.Total, got.Refund.Amount)
	require.Equal(t, []int64{50, 49}, []int64{stockOf(t, s.lamp), stockOf(t, s.mug)})
	require.Zero(t, balanceOf(t, s.owner).Held)

	require.Equal(t, "paid", getOrder(t, s.buyer, mug.ID).Status)
	requireStatus(t, http.StatusOK, s.rival, http.MethodPost, fmt.Sprintf("/api/orders/%d/shipments", mug.ID), dto.CreateShipmentRequest{Courier: "JNE", TrackingNumber: "T2"})
	cancel(s.buyer, mug.ID, http.StatusConflict)
	requireNotified(t, s.buyer, "order_cancelled")
	requireNotified(t, s.owner, "seller_cancelled")
}

// TestUnshippedOrderIsRefunded lets the deadline of one shop pass. The order of the
// other shop goes on, and the voucher use comes back only with the last order.
func TestUnshippedOrderIsRefunded(t *testing.T) {
	s := seedTwoShops(t)
	createdID(t, adminToken(t), "/api/vouchers", dto.CreateVoucherRequest{Code: "ALL700", DiscountType: "amount", DiscountValue: 700, ExpiresAt: time.Now().Add(time.Hour)})
	used := func() (n int64) {
		require.NoError(t, db.Raw("select used_count from vouchers where code = 'ALL700'").Scan(&n).Error)
		return n
	}
	_, lamp, mug := s.checkout(t, "ALL700")
	require.Zero(t, balanceOf(t, s.owner).Held, "unpaid money is not held")
	s.pay(t, lamp.ID)
	require.Equal(t, dto.SellerBalanceResponse{Held: 2000}, balanceOf(t, s.owner), "the platform pays its own voucher")
	require.WithinDuration(t, time.Now().Add(3*24*time.Hour), getOrder(t, s.owner, lamp.ID).ExpiresAt, time.Minute)

	passDeadline(t, lamp.ID)
	got := requireOrderStatusSoon(t, s.buyer, lamp.ID, "cancelled")
	require.Equal(t, int64(25800), got.Refund.Amount, "the buyer gets what they paid")
	require.Equal(t, "not_shipped", got.Refund.Reason)
	require.Equal(t, "paid", getOrder(t, s.buyer, mug.ID).Status)
	require.Equal(t, []int64{50, 49}, []int64{stockOf(t, s.lamp), stockOf(t, s.mug)})
	require.Equal(t, int64(1), used(), "the other order still uses the voucher")
	require.Zero(t, balanceOf(t, s.owner).Held)
	requireStatus(t, http.StatusConflict, s.owner, http.MethodPost, fmt.Sprintf("/api/orders/%d/shipments", lamp.ID), dto.CreateShipmentRequest{Courier: "JNE", TrackingNumber: "T1"})

	passDeadline(t, mug.ID)
	requireOrderStatusSoon(t, s.buyer, mug.ID, "cancelled")
	require.Zero(t, used())
	requireNotified(t, s.buyer, "order_paid", "order_not_shipped")
	requireNotified(t, s.owner, "seller_to_ship", "seller_not_shipped")
}

// TestShippedOrderCompletesByItself releases the money without the buyer.
func TestShippedOrderCompletesByItself(t *testing.T) {
	s := seedTwoShops(t)
	createdID(t, s.owner, "/api/vouchers", dto.CreateVoucherRequest{Code: "SHOP100", DiscountType: "amount", DiscountValue: 100, ExpiresAt: time.Now().Add(time.Hour)})
	lamp, _ := s.ship(t, "SHOP100")
	require.WithinDuration(t, time.Now().Add(7*24*time.Hour), getOrder(t, s.buyer, lamp.ID).ExpiresAt, time.Minute)
	require.Equal(t, dto.SellerBalanceResponse{Held: 1900}, balanceOf(t, s.owner), "the shop pays its own voucher")

	passDeadline(t, lamp.ID)
	requireOrderStatusSoon(t, s.buyer, lamp.ID, "completed")
	require.Equal(t, dto.SellerBalanceResponse{Released: 1900, Available: 1900}, balanceOf(t, s.owner))
	requireStatus(t, http.StatusConflict, s.buyer, http.MethodPost, fmt.Sprintf("/api/orders/%d/return", lamp.ID), dto.RequestReturnRequest{Reason: "damaged"})
	requireNotified(t, s.owner, "seller_paid_out")
}

// TestReturnIsAgreedOrDecided walks every end of a return request.
func TestReturnIsAgreedOrDecided(t *testing.T) {
	s := seedTwoShops(t)
	admin := adminToken(t)
	path := func(id int64, step string) string { return fmt.Sprintf("/api/orders/%d/return%s", id, step) }
	request := dto.RequestReturnRequest{Reason: "damaged", Detail: "the glass is broken"}
	dispute := dto.DisputeReturnRequest{Note: "it was fine"}
	open := func() int64 {
		lamp, _ := s.ship(t, "")
		requireStatus(t, http.StatusOK, s.buyer, http.MethodPost, path(lamp.ID, ""), request)
		return lamp.ID
	}

	// Rights: only the buyer asks, and only the shop or an admin answers.
	lamp, mug := s.ship(t, "")
	requireStatus(t, http.StatusConflict, s.buyer, http.MethodPost, path(mug.ID, ""), request)
	requireStatus(t, http.StatusNotFound, s.owner, http.MethodPost, path(lamp.ID, ""), request)
	requireStatus(t, http.StatusBadRequest, s.buyer, http.MethodPost, path(lamp.ID, ""), dto.RequestReturnRequest{Reason: "bored"})
	requireStatus(t, http.StatusConflict, s.owner, http.MethodPost, path(lamp.ID, "/approve"), nil)
	requireStatus(t, http.StatusOK, s.buyer, http.MethodPost, path(lamp.ID, ""), request)
	requireStatus(t, http.StatusConflict, s.buyer, http.MethodPost, path(lamp.ID, ""), request)
	require.WithinDuration(t, time.Now().Add(3*24*time.Hour), getOrder(t, s.owner, lamp.ID).ExpiresAt, time.Minute)
	for _, token := range []string{s.buyer, s.rival} {
		for _, step := range []string{"/approve", "/reject"} {
			requireStatus(t, http.StatusForbidden, token, http.MethodPost, path(lamp.ID, step), nil)
		}
		requireStatus(t, http.StatusForbidden, token, http.MethodPost, path(lamp.ID, "/dispute"), dispute)
	}
	requireStatus(t, http.StatusConflict, admin, http.MethodPost, path(lamp.ID, "/reject"), nil)

	// The seller agrees.
	held := balanceOf(t, s.owner).Held
	stock := stockOf(t, s.lamp)
	requireStatus(t, http.StatusOK, s.owner, http.MethodPost, path(lamp.ID, "/approve"), nil)
	got := getOrder(t, s.buyer, lamp.ID)
	require.Equal(t, "refunded", got.Status)
	require.Equal(t, int64(26000), got.Refund.Amount)
	require.Equal(t, "approved", got.Return.Decision)
	require.Equal(t, held-2000, balanceOf(t, s.owner).Held)
	require.Equal(t, stock, stockOf(t, s.lamp), "the seller decides whether the goods can be sold again")
	requireStatus(t, http.StatusConflict, s.owner, http.MethodPost, path(lamp.ID, "/approve"), nil)
	requireStatus(t, http.StatusConflict, s.buyer, http.MethodPost, fmt.Sprintf("/api/orders/%d/complete", lamp.ID), nil)

	// The seller disputes, and the admin decides for the seller.
	id := open()
	photo := []byte("\x89PNG\r\n\x1a\n broken lamp")
	status, _ := uploadPhoto(t, s.owner, path(id, "/photos"), photo)
	require.Equal(t, http.StatusNotFound, status, "only the buyer adds a photo")
	status, _ = uploadPhoto(t, s.buyer, path(id, "/photos"), []byte("<script>"))
	require.Equal(t, http.StatusBadRequest, status)
	for range 5 {
		status, _ = uploadPhoto(t, s.buyer, path(id, "/photos"), photo)
		require.Equal(t, http.StatusOK, status)
	}
	status, _ = uploadPhoto(t, s.buyer, path(id, "/photos"), photo)
	require.Equal(t, http.StatusConflict, status, "at most 5 photos")
	photoIDs := getOrder(t, s.owner, id).Return.PhotoIDs
	require.Len(t, photoIDs, 5)
	photoPath := path(id, fmt.Sprintf("/photos/%d", photoIDs[0]))
	for _, token := range []string{s.buyer, s.owner, admin} {
		status, body := doProductRequest(t, token, http.MethodGet, photoPath, nil)
		require.Equal(t, http.StatusOK, status)
		require.Equal(t, photo, body)
	}
	requireStatus(t, http.StatusNotFound, s.rival, http.MethodGet, photoPath, nil)
	requireStatus(t, http.StatusUnauthorized, "", http.MethodGet, photoPath, nil)
	requireStatus(t, http.StatusBadRequest, s.owner, http.MethodPost, path(id, "/dispute"), dto.DisputeReturnRequest{Note: "  "})
	requireStatus(t, http.StatusOK, s.owner, http.MethodPost, path(id, "/dispute"), dispute)
	requireStatus(t, http.StatusForbidden, s.owner, http.MethodPost, path(id, "/reject"), nil)
	requireStatus(t, http.StatusForbidden, s.buyer, http.MethodGet, "/api/orders?scope=all&status=return_disputed", nil)
	status, data := doOrderRequest(t, admin, http.MethodGet, "/api/orders?scope=all&status=return_disputed", nil)
	require.Equal(t, http.StatusOK, status, string(data))
	list := response.WebResponse[dto.ListOrdersResponse]{}
	require.NoError(t, json.Unmarshal(data, &list))
	require.Len(t, list.Data.Items, 1)
	require.Equal(t, id, list.Data.Items[0].ID)
	require.Nil(t, list.Data.Items[0].Checkout)
	require.Equal(t, "it was fine", list.Data.Items[0].Return.SellerNote)
	passDeadline(t, id)
	time.Sleep(12 * time.Second)
	require.Equal(t, "return_disputed", getOrder(t, s.buyer, id).Status, "a dispute has no deadline")
	requireStatus(t, http.StatusOK, admin, http.MethodPost, path(id, "/reject"), dto.DecideReturnRequest{Note: "the photo shows no damage"})
	got = getOrder(t, s.buyer, id)
	require.Equal(t, []string{"completed", "rejected", "it was fine"}, []string{got.Status, got.Return.Decision, got.Return.SellerNote})
	require.Nil(t, got.Refund)
	require.Equal(t, int64(2000), balanceOf(t, s.owner).Released)

	// The buyer confirms the receipt, which ends the request.
	id = open()
	requireStatus(t, http.StatusOK, s.buyer, http.MethodPost, fmt.Sprintf("/api/orders/%d/complete", id), nil)
	got = getOrder(t, s.buyer, id)
	require.Equal(t, []string{"completed", "withdrawn"}, []string{got.Status, got.Return.Decision})

	// The seller does not answer.
	id = open()
	passDeadline(t, id)
	require.Equal(t, "returned", requireOrderStatusSoon(t, s.buyer, id, "refunded").Refund.Reason)
	requireNotified(t, s.buyer, "order_refunded", "order_return_disputed", "order_return_rejected")
	requireNotified(t, s.owner, "seller_return_requested", "seller_refunded", "seller_paid_out")
}

// TestReceiptAndRefundRace lets the buyer confirm the receipt while the seller
// approves the return. The money must go to exactly one of them.
func TestReceiptAndRefundRace(t *testing.T) {
	s := seedTwoShops(t)
	for range 5 {
		lamp, _ := s.ship(t, "")
		requireStatus(t, http.StatusOK, s.buyer, http.MethodPost, fmt.Sprintf("/api/orders/%d/return", lamp.ID), dto.RequestReturnRequest{Reason: "other"})
		released := balanceOf(t, s.owner).Released
		wg := sync.WaitGroup{}
		statuses := make([]int, 2)
		wg.Go(func() {
			statuses[0], _, _ = rawCancelExpiryRequest(s.buyer, http.MethodPost, fmt.Sprintf("/api/orders/%d/complete", lamp.ID), nil)
		})
		wg.Go(func() {
			statuses[1], _, _ = rawCancelExpiryRequest(s.owner, http.MethodPost, fmt.Sprintf("/api/orders/%d/return/approve", lamp.ID), nil)
		})
		wg.Wait()
		require.ElementsMatch(t, []int{http.StatusOK, http.StatusConflict}, statuses)
		got := getOrder(t, s.buyer, lamp.ID)
		if statuses[0] == http.StatusOK {
			require.Equal(t, "completed", got.Status)
			require.Nil(t, got.Refund)
			require.Equal(t, released+2000, balanceOf(t, s.owner).Released)
			continue
		}
		require.Equal(t, "refunded", got.Status)
		require.NotNil(t, got.Refund)
		require.Equal(t, released, balanceOf(t, s.owner).Released)
	}
}
