package e2etest

import (
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/internal/inbound/http/response"
	"github.com/fasthttp/websocket"
	"github.com/stretchr/testify/require"
)

func doNotificationRequest(t *testing.T, token, method, path string, body any) (int, []byte) {
	t.Helper()
	return doProductRequest(t, token, method, path, body)
}

func listNotifications(t *testing.T, token string) dto.ListNotificationsResponse {
	t.Helper()
	status, data := doNotificationRequest(t, token, http.MethodGet, "/api/notifications?limit=100", nil)
	require.Equal(t, http.StatusOK, status, string(data))
	body := &response.WebResponse[dto.ListNotificationsResponse]{}
	require.NoError(t, json.Unmarshal(data, body))
	return body.Data
}

func waitForNotifications(t *testing.T, token string, want int) dto.ListNotificationsResponse {
	t.Helper()
	deadline := time.Now().Add(30 * time.Second)
	for {
		list := listNotifications(t, token)
		if len(list.Items) >= want {
			return list
		}
		if time.Now().After(deadline) {
			require.FailNowf(t, "notifications did not arrive", "got %d, want %d", len(list.Items), want)
		}
		time.Sleep(500 * time.Millisecond)
	}
}

func TestNotificationFlow(t *testing.T) {
	ClearAll()

	token := registerAndLoginDefaultUser(t)
	order := seedPaidOrder(t, token)

	// Paid notification arrives via outbox -> Kafka -> consumer. The
	// seller gets other news, so it does not count here.
	list := waitForNotifications(t, token, 1)
	require.Equal(t, int64(1), list.UnreadCount)
	var paid *dto.NotificationResponse
	for i := range list.Items {
		if list.Items[i].Type == entity.NotificationTypeOrderPaid {
			paid = &list.Items[i]
		}
	}
	require.NotNil(t, paid)
	require.Equal(t, order.ID, paid.OrderID)
	require.Nil(t, paid.ReadAt)

	// Ship: shipped notification with the tracking number.
	status, data := doShipmentRequest(t, shopToken(t), http.MethodPost, fmt.Sprintf("/api/orders/%d/shipments", order.ID), dto.CreateShipmentRequest{Courier: "jne", Service: "REG", TrackingNumber: "TRK-NOTIF-1"})
	require.Equal(t, http.StatusOK, status, string(data))

	// Complete: completed notification.
	status, data = doShipmentRequest(t, token, http.MethodPost, fmt.Sprintf("/api/orders/%d/complete", order.ID), nil)
	require.Equal(t, http.StatusOK, status, string(data))

	list = waitForNotifications(t, token, 3)
	require.Equal(t, int64(3), list.UnreadCount)
	types := map[string]dto.NotificationResponse{}
	for _, item := range list.Items {
		types[item.Type] = item
	}
	require.Contains(t, types, entity.NotificationTypeOrderShipped)
	require.Contains(t, types[entity.NotificationTypeOrderShipped].Message, "TRK-NOTIF-1")
	require.Contains(t, types, entity.NotificationTypeOrderCompleted)

	// Unread-count endpoint agrees with the list.
	status, data = doNotificationRequest(t, token, http.MethodGet, "/api/notifications/unread-count", nil)
	require.Equal(t, http.StatusOK, status, string(data))
	countBody := &response.WebResponse[dto.UnreadCountResponse]{}
	require.NoError(t, json.Unmarshal(data, countBody))
	require.Equal(t, int64(3), countBody.Data.UnreadCount)

	// Mark one read: count drops, replay is a no-op.
	status, data = doNotificationRequest(t, token, http.MethodPut, fmt.Sprintf("/api/notifications/%d/read", paid.ID), nil)
	require.Equal(t, http.StatusOK, status, string(data))
	marked := &response.WebResponse[dto.NotificationResponse]{}
	require.NoError(t, json.Unmarshal(data, marked))
	require.NotNil(t, marked.Data.ReadAt)
	require.Equal(t, paid.OrderID, marked.Data.OrderID)
	require.Equal(t, paid.Title, marked.Data.Title)

	status, _ = doNotificationRequest(t, token, http.MethodPut, fmt.Sprintf("/api/notifications/%d/read", paid.ID), nil)
	require.Equal(t, http.StatusOK, status)

	status, data = doNotificationRequest(t, token, http.MethodGet, "/api/notifications/unread-count", nil)
	require.Equal(t, http.StatusOK, status, string(data))
	require.NoError(t, json.Unmarshal(data, countBody))
	require.Equal(t, int64(2), countBody.Data.UnreadCount)

	// Mark all read: count reaches zero.
	status, data = doNotificationRequest(t, token, http.MethodPut, "/api/notifications/read-all", nil)
	require.Equal(t, http.StatusOK, status, string(data))

	status, data = doNotificationRequest(t, token, http.MethodGet, "/api/notifications/unread-count", nil)
	require.Equal(t, http.StatusOK, status, string(data))
	require.NoError(t, json.Unmarshal(data, countBody))
	require.Equal(t, int64(0), countBody.Data.UnreadCount)

	waitForNotifications(t, shopToken(t), 2)

	// Exactly one row per event for this order: three for the buyer, two for the seller.
	var count int64
	require.NoError(t, db.Model(&entity.Notification{}).Where("order_id = ?", order.ID).Count(&count).Error)
	require.Equal(t, int64(5), count)
}

func TestNotificationRejectsForeignAndUnknown(t *testing.T) {
	ClearAll()

	ownerToken := registerAndLoginDefaultUser(t)
	seedPaidOrder(t, ownerToken)
	list := waitForNotifications(t, ownerToken, 1)
	paidID := list.Items[0].ID

	registerUser(t, "notifbob", "secret123456", "Notif Bob")
	otherToken := loginUser(t, "notifbob", "secret123456")

	// Another user sees an empty inbox and cannot mark the row read.
	status, data := doNotificationRequest(t, otherToken, http.MethodGet, "/api/notifications", nil)
	require.Equal(t, http.StatusOK, status, string(data))
	otherList := &response.WebResponse[dto.ListNotificationsResponse]{}
	require.NoError(t, json.Unmarshal(data, otherList))
	require.Empty(t, otherList.Data.Items)

	status, _ = doNotificationRequest(t, otherToken, http.MethodPut, fmt.Sprintf("/api/notifications/%d/read", paidID), nil)
	require.Equal(t, http.StatusNotFound, status)

	status, _ = doNotificationRequest(t, otherToken, http.MethodPut, "/api/notifications/999999/read", nil)
	require.Equal(t, http.StatusNotFound, status)
}

// TestNotificationSignal waits on an open connection and loads the news at the signal.
func TestNotificationSignal(t *testing.T) {
	s := seedTwoShops(t)
	open := func(token string) *websocket.Conn {
		url := "ws" + strings.TrimPrefix(e2eBaseURL(), "http") + "/api/chats/_ws"
		conn, _, err := websocket.DefaultDialer.Dial(url, http.Header{"Origin": {"http://localhost:5173"}, "Cookie": {"access_token=" + token}})
		require.NoError(t, err)
		t.Cleanup(func() { _ = conn.Close() })
		return conn
	}
	signal := func(page *websocket.Conn, wait time.Duration) {
		t.Helper()
		require.NoError(t, page.SetReadDeadline(time.Now().Add(wait)))
		for {
			_, data, err := page.ReadMessage()
			require.NoError(t, err)
			if string(data) != `{"type":"alive"}` {
				require.JSONEq(t, `{"type":"notification"}`, string(data))
				return
			}
		}
	}
	types := func(token string) []string {
		found := []string{}
		for _, item := range listNotifications(t, token).Items {
			found = append(found, item.Type)
		}
		return found
	}
	owner, buyer := open(s.owner), open(s.buyer)
	lamp, _ := s.ship(t, "")
	signal(owner, 30*time.Second)
	require.Contains(t, types(s.owner), entity.NotificationTypeSellerToShip)
	signal(buyer, 30*time.Second)
	require.NotEmpty(t, types(s.buyer))

	requireStatus(t, http.StatusOK, s.buyer, http.MethodPost, fmt.Sprintf("/api/orders/%d/complete", lamp.ID), nil)
	var productID int64
	require.NoError(t, db.Raw("select id from products where slug = 'quokka-lamp'").Scan(&productID).Error)
	reviews := fmt.Sprintf("/api/products/%d/reviews", productID)
	shop := open(s.owner)
	time.Sleep(time.Second)
	id := createdID(t, s.buyer, reviews, dto.CreateProductReviewRequest{Rating: 5})
	signal(shop, 2*time.Second)
	require.Contains(t, types(s.owner), entity.NotificationTypeReviewReceived)
	require.Eventually(t, func() bool {
		return slices.Contains(types(s.buyer), entity.NotificationTypeOrderCompleted)
	}, 30*time.Second, 500*time.Millisecond)
	page := open(s.buyer)
	time.Sleep(time.Second)
	requireStatus(t, http.StatusOK, s.owner, http.MethodPut, fmt.Sprintf("%s/%d/reply", reviews, id), dto.ReplyToReviewRequest{Text: "Thank you"})
	signal(page, 2*time.Second)
	require.Contains(t, types(s.buyer), entity.NotificationTypeReviewReplied)
}
