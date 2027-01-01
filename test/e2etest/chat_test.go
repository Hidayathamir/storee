package e2etest

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/internal/inbound/http/response"
	"github.com/fasthttp/websocket"
	"github.com/stretchr/testify/require"
)

func getData[T any](t *testing.T, token, path string) T {
	t.Helper()
	status, data := doProductRequest(t, token, http.MethodGet, path, nil)
	require.Equal(t, http.StatusOK, status, string(data))
	res := response.WebResponse[T]{}
	require.NoError(t, json.Unmarshal(data, &res))
	return res.Data
}

func userIDOf(t *testing.T, token string) int64 {
	t.Helper()
	return getData[dto.UserResponse](t, token, "/api/users/_current").ID
}

func message(to int64, content, clientID string) dto.SendChatRequest {
	return dto.SendChatRequest{RecipientID: to, Content: content, ClientMessageID: clientID}
}

func unreadChats(t *testing.T, token string) int64 {
	t.Helper()
	return getData[dto.UnreadCountResponse](t, token, "/api/chats/unread-count").UnreadCount
}

func TestChatBetweenBuyerAndShop(t *testing.T) {
	shop, _, lampID := seedShop(t)
	buyer, stranger := otherUser(t, "buyer"), otherUser(t, "stranger")
	shopID, buyerID, strangerID := userIDOf(t, shop), userIDOf(t, buyer), userIDOf(t, stranger)

	// The shop cannot write first, and two users without a shop cannot write.
	requireStatus(t, http.StatusForbidden, shop, http.MethodPost, "/api/chats", message(buyerID, "spam", "s0"))
	requireStatus(t, http.StatusForbidden, buyer, http.MethodPost, "/api/chats", message(strangerID, "hi", "b0"))
	requireStatus(t, http.StatusBadRequest, buyer, http.MethodPost, "/api/chats", message(buyerID, "me", "b0"))
	requireStatus(t, http.StatusNotFound, buyer, http.MethodPost, "/api/chats", message(999999999, "hi", "b0"))
	requireStatus(t, http.StatusUnauthorized, "", http.MethodGet, "/api/chats", nil)

	// A draft or a deleted product does not make a shop.
	productID := createdID(t, stranger, "/api/products", dto.CreateProductRequest{Name: "Cup", Slug: "cup", CategoryID: categoryOf(t, lampID), Status: "draft"})
	requireStatus(t, http.StatusForbidden, buyer, http.MethodPost, "/api/chats", message(strangerID, "hi", "b0"))
	require.NoError(t, db.Exec("update products set status = 'active', deleted_at = now() where id = ?", productID).Error)
	requireStatus(t, http.StatusForbidden, buyer, http.MethodPost, "/api/chats", message(strangerID, "hi", "b0"))

	first := createdID(t, buyer, "/api/chats", message(shopID, "Is it in stock?", "b1"))
	require.Equal(t, first, createdID(t, buyer, "/api/chats", message(shopID, "Is it in stock?", "b1")), "a repeated request")
	requireStatus(t, http.StatusConflict, buyer, http.MethodPost, "/api/chats", message(shopID, "other text", "b1"))
	second := createdID(t, buyer, "/api/chats", message(shopID, "Hello?", "b2"))
	require.Equal(t, int64(2), unreadChats(t, shop))
	require.Zero(t, unreadChats(t, buyer))

	// Only the buyer who read the answer lowers the number of unread messages.
	requireStatus(t, http.StatusOK, shop, http.MethodPut, fmt.Sprintf("/api/chats/%d/read", buyerID), dto.MarkChatReadRequest{UpToID: first})
	require.Equal(t, int64(1), unreadChats(t, shop))
	requireStatus(t, http.StatusOK, stranger, http.MethodPut, fmt.Sprintf("/api/chats/%d/read", buyerID), dto.MarkChatReadRequest{UpToID: second})
	requireStatus(t, http.StatusOK, buyer, http.MethodPut, fmt.Sprintf("/api/chats/%d/read", shopID), dto.MarkChatReadRequest{UpToID: second})
	require.Equal(t, int64(1), unreadChats(t, shop))

	// The shop may answer a buyer who wrote.
	answer := createdID(t, shop, "/api/chats", message(buyerID, "Yes", "b1"))
	createdID(t, stranger, "/api/chats", message(shopID, "Discount?", "x1"))

	list := getData[dto.ListConversationsResponse](t, shop, "/api/chats?limit=1")
	require.True(t, list.HasMore)
	require.Equal(t, strangerID, list.Items[0].Peer.ID)
	next := getData[dto.ListConversationsResponse](t, shop, fmt.Sprintf("/api/chats?limit=1&before_id=%d", list.Items[0].LastChat.ID))
	require.False(t, next.HasMore)
	require.Equal(t, buyerID, next.Items[0].Peer.ID)
	require.Equal(t, "buyer", next.Items[0].Peer.Username)
	require.Equal(t, answer, next.Items[0].LastChat.ID)
	require.Equal(t, int64(1), next.Items[0].UnreadCount)

	thread := getData[dto.ThreadResponse](t, buyer, fmt.Sprintf("/api/chats/%d?limit=2", shopID))
	require.True(t, thread.HasMore)
	require.Equal(t, []int64{answer, second}, []int64{thread.Items[0].ID, thread.Items[1].ID})
	thread = getData[dto.ThreadResponse](t, buyer, fmt.Sprintf("/api/chats/%d?before_id=%d", shopID, second))
	require.False(t, thread.HasMore)
	require.Len(t, thread.Items, 1)
	require.NotNil(t, thread.Items[0].ReadAt)
	require.Len(t, getData[dto.ThreadResponse](t, buyer, fmt.Sprintf("/api/chats/%d?before_id=9999999999", shopID)).Items, 3)

	// A chat goes on when the shop has no active product any more.
	require.NoError(t, db.Exec("update products set status = 'draft' where id = ?", lampID).Error)
	createdID(t, buyer, "/api/chats", message(shopID, "Thanks", "b3"))
	requireStatus(t, http.StatusForbidden, otherUser(t, "late"), http.MethodPost, "/api/chats", message(shopID, "hi", "l1"))

	// Another user sees nothing of this conversation.
	require.Empty(t, getData[dto.ThreadResponse](t, stranger, fmt.Sprintf("/api/chats/%d", buyerID)).Items)
}

func TestChatShowsTheProduct(t *testing.T) {
	s := seedTwoShops(t)
	ownerID := userIDOf(t, s.owner)
	productOf := func(variantID int64) *int64 {
		variant := entity.ProductVariant{}
		require.NoError(t, db.First(&variant, variantID).Error)
		return &variant.ProductID
	}
	lamp, mug := productOf(s.lamp), productOf(s.mug)

	ask := message(ownerID, "Is it bright?", "p1")
	ask.ProductID = mug
	requireStatus(t, http.StatusNotFound, s.buyer, http.MethodPost, "/api/chats", ask)
	ask.ProductID = lamp
	id := createdID(t, s.buyer, "/api/chats", ask)
	require.Equal(t, id, createdID(t, s.buyer, "/api/chats", ask), "a repeated request")

	path := fmt.Sprintf("/api/chats/%d", userIDOf(t, s.buyer))
	chat := getData[dto.ThreadResponse](t, s.owner, path).Items[0]
	require.Equal(t, "Quokka Lamp", chat.Product.Name)
	require.Equal(t, int64(1000), *chat.Product.Price)

	require.NoError(t, db.Exec("update products set status = 'draft' where id = ?", *lamp).Error)
	chat = getData[dto.ThreadResponse](t, s.owner, path).Items[0]
	require.Equal(t, *lamp, *chat.ProductID)
	require.Nil(t, chat.Product)
	require.Equal(t, id, createdID(t, s.buyer, "/api/chats", ask), "a repeated request after the product is gone")
	ask.ClientMessageID = "p2"
	requireStatus(t, http.StatusNotFound, s.buyer, http.MethodPost, "/api/chats", ask)
}

func TestShopMayWriteFirstToItsCustomer(t *testing.T) {
	s := seedTwoShops(t)
	s.checkout(t, "")
	buyerID := userIDOf(t, s.buyer)
	require.NoError(t, db.Exec("update products set status = 'draft'").Error)
	createdID(t, s.buyer, "/api/chats", message(userIDOf(t, s.owner), "Where is my order?", "1"))
	createdID(t, s.owner, "/api/chats", message(buyerID, "Which color?", "1"))
	createdID(t, s.rival, "/api/chats", message(buyerID, "Which size?", "1"))
	require.Equal(t, int64(2), unreadChats(t, s.buyer))
}

func TestSameChatMessageSentAtTheSameTimeIsStoredOnce(t *testing.T) {
	shop, _, _ := seedShop(t)
	buyer := otherUser(t, "buyer")
	shopID := userIDOf(t, shop)
	var wg sync.WaitGroup
	statuses := make([]int, 8)
	for i := range statuses {
		wg.Go(func() {
			statuses[i], _ = doProductRequest(t, buyer, http.MethodPost, "/api/chats", message(shopID, "hi", "same"))
		})
	}
	wg.Wait()
	for _, status := range statuses {
		require.Equal(t, http.StatusOK, status)
	}
	var count int64
	require.NoError(t, db.Model(&entity.Chat{}).Count(&count).Error)
	require.Equal(t, int64(1), count)
}

// sendPhoto sends the file and returns the status and the body.
func sendPhoto(t *testing.T, token string, to int64, clientID string, data []byte) (int, []byte) {
	t.Helper()
	return uploadPhoto(t, token, fmt.Sprintf("/api/chats/%d/photos", to), data, "client_message_id", clientID)
}

// uploadPhoto sends the file with form fields, given as pairs of name and value.
func uploadPhoto(t *testing.T, token, path string, data []byte, fields ...string) (int, []byte) {
	t.Helper()
	body := &bytes.Buffer{}
	form := multipart.NewWriter(body)
	for i := 0; i < len(fields); i += 2 {
		require.NoError(t, form.WriteField(fields[i], fields[i+1]))
	}
	file, err := form.CreateFormFile("file", "photo.png")
	require.NoError(t, err)
	_, err = file.Write(data)
	require.NoError(t, err)
	require.NoError(t, form.Close())
	req, err := http.NewRequest(http.MethodPost, e2eBaseURL()+path, body)
	require.NoError(t, err)
	req.Header.Set("Content-Type", form.FormDataContentType())
	req.Header.Set("Authorization", bearerToken(token))
	res, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer func() { require.NoError(t, res.Body.Close()) }()
	out, err := io.ReadAll(res.Body)
	require.NoError(t, err)
	return res.StatusCode, out
}

func TestChatPhotoIsPrivate(t *testing.T) {
	shop, _, _ := seedShop(t)
	buyer, stranger := otherUser(t, "buyer"), otherUser(t, "stranger")
	shopID, buyerID := userIDOf(t, shop), userIDOf(t, buyer)
	photo := []byte("\x89PNG\r\n\x1a\n broken lamp")

	status, _ := sendPhoto(t, shop, buyerID, "p0", photo)
	require.Equal(t, http.StatusForbidden, status, "a shop cannot write first")
	status, _ = sendPhoto(t, buyer, shopID, "p1", []byte("<script>"))
	require.Equal(t, http.StatusBadRequest, status)

	var ids []int64
	for range 2 {
		status, body := sendPhoto(t, buyer, shopID, "p1", photo)
		require.Equal(t, http.StatusOK, status, string(body))
		res := response.WebResponse[dto.ChatResponse]{}
		require.NoError(t, json.Unmarshal(body, &res))
		require.True(t, res.Data.HasPhoto)
		ids = append(ids, res.Data.ID)
	}
	require.Equal(t, ids[0], ids[1], "a repeated request")
	status, _ = sendPhoto(t, buyer, shopID, "p1", append(photo, '!'))
	require.Equal(t, http.StatusConflict, status, "the same id with another photo")
	require.Equal(t, int64(1), unreadChats(t, shop))
	require.True(t, getData[dto.ListConversationsResponse](t, shop, "/api/chats").Items[0].LastChat.HasPhoto)

	path := fmt.Sprintf("/api/chats/photos/%d", ids[0])
	for _, token := range []string{buyer, shop} {
		status, body := doProductRequest(t, token, http.MethodGet, path, nil)
		require.Equal(t, http.StatusOK, status)
		require.Equal(t, photo, body)
	}
	requireStatus(t, http.StatusNotFound, stranger, http.MethodGet, path, nil)
	requireStatus(t, http.StatusNotFound, adminToken(t), http.MethodGet, path, nil)
	requireStatus(t, http.StatusUnauthorized, "", http.MethodGet, path, nil)

	// The storage itself refuses a reader without credentials.
	chat := entity.Chat{}
	require.NoError(t, db.First(&chat, ids[0]).Error)
	res, err := http.Get("http://127.0.0.1:19100/chat-photo/" + *chat.PhotoKey)
	require.NoError(t, err)
	require.NoError(t, res.Body.Close())
	require.Equal(t, http.StatusForbidden, res.StatusCode)
	for _, dir := range []string{"/image/chat-photo/", "/image/image/../chat-photo/", "/image/image/%2e%2e/chat-photo/", "/image/image/%252e%252e/chat-photo/"} {
		res, err := http.Get(e2eBaseURL() + dir + *chat.PhotoKey)
		require.NoError(t, err)
		require.NoError(t, res.Body.Close())
		require.GreaterOrEqual(t, res.StatusCode, http.StatusBadRequest, dir)
	}
}

func TestBlockedUsersCannotWrite(t *testing.T) {
	shop, _, _ := seedShop(t)
	buyer := otherUser(t, "buyer")
	shopID, buyerID := userIDOf(t, shop), userIDOf(t, buyer)
	toShop, toBuyer := fmt.Sprintf("/api/chats/%d", shopID), fmt.Sprintf("/api/chats/%d", buyerID)
	createdID(t, buyer, "/api/chats", message(shopID, "hi", "1"))

	for range 2 {
		requireStatus(t, http.StatusOK, shop, http.MethodPut, toBuyer+"/block", nil)
	}
	requireStatus(t, http.StatusForbidden, buyer, http.MethodPost, "/api/chats", message(shopID, "hello?", "2"))
	requireStatus(t, http.StatusForbidden, shop, http.MethodPost, "/api/chats", message(buyerID, "what", "1"))
	status, _ := sendPhoto(t, buyer, shopID, "p", []byte("\x89PNG\r\n\x1a\n"))
	require.Equal(t, http.StatusForbidden, status)
	require.True(t, getData[dto.ThreadResponse](t, shop, toBuyer).Blocked)
	thread := getData[dto.ThreadResponse](t, buyer, toShop)
	require.False(t, thread.Blocked)
	require.Len(t, thread.Items, 1, "old messages stay")

	// The blocked user cannot remove the block.
	requireStatus(t, http.StatusOK, buyer, http.MethodDelete, toShop+"/block", nil)
	requireStatus(t, http.StatusForbidden, buyer, http.MethodPost, "/api/chats", message(shopID, "hello?", "2"))
	requireStatus(t, http.StatusOK, shop, http.MethodDelete, toBuyer+"/block", nil)
	createdID(t, buyer, "/api/chats", message(shopID, "hello?", "2"))
	requireStatus(t, http.StatusBadRequest, buyer, http.MethodPut, toBuyer+"/block", nil)
}

func TestAdminSeesOnlyTheReportedMessages(t *testing.T) {
	shop, _, _ := seedShop(t)
	buyer, admin := otherUser(t, "buyer"), adminToken(t)
	shopID, buyerID := userIDOf(t, shop), userIDOf(t, buyer)
	reportShop := fmt.Sprintf("/api/chats/%d/reports", shopID)
	report := dto.CreateChatReportRequest{Reason: "fraud", Note: "asks for my password"}
	photo := []byte("\x89PNG\r\n\x1a\n evidence")

	createdID(t, buyer, "/api/chats", message(shopID, "hi", "1"))
	requireStatus(t, http.StatusBadRequest, buyer, http.MethodPost, reportShop, report)
	status, body := sendPhoto(t, shop, buyerID, "p1", photo)
	require.Equal(t, http.StatusOK, status, string(body))
	id := createdID(t, buyer, reportShop, report)
	requireStatus(t, http.StatusConflict, buyer, http.MethodPost, reportShop, report)
	status, body = sendPhoto(t, shop, buyerID, "p2", append(photo, '2'))
	require.Equal(t, http.StatusOK, status, string(body))
	later := response.WebResponse[dto.ChatResponse]{}
	require.NoError(t, json.Unmarshal(body, &later))

	path := fmt.Sprintf("/api/chats/_reports/%d", id)
	for _, token := range []string{buyer, shop} {
		requireStatus(t, http.StatusForbidden, token, http.MethodGet, "/api/chats/_reports", nil)
		requireStatus(t, http.StatusForbidden, token, http.MethodGet, path, nil)
		requireStatus(t, http.StatusForbidden, token, http.MethodPut, path+"/resolve", nil)
	}
	list := getData[dto.ListChatReportsResponse](t, admin, "/api/chats/_reports")
	require.Len(t, list.Items, 1)
	require.Equal(t, []int64{id, buyerID, shopID}, []int64{list.Items[0].ID, list.Items[0].Reporter.ID, list.Items[0].Reported.ID})
	detail := getData[dto.ChatReportDetailResponse](t, admin, path)
	require.Equal(t, "asks for my password", detail.Report.Note)
	require.Len(t, detail.Chats, 2, "without the message after the report")
	status, body = doProductRequest(t, admin, http.MethodGet, fmt.Sprintf("%s/photos/%d", path, detail.Chats[0].ID), nil)
	require.Equal(t, http.StatusOK, status)
	require.Equal(t, photo, body)
	requireStatus(t, http.StatusNotFound, admin, http.MethodGet, fmt.Sprintf("%s/photos/%d", path, later.Data.ID), nil)

	// An admin does not handle a report about their own chat.
	require.NoError(t, db.Exec("update users set is_admin = true where id = ?", shopID).Error)
	shop = loginUser(t, defaultUsername, defaultUserPassword)
	require.Empty(t, getData[dto.ListChatReportsResponse](t, shop, "/api/chats/_reports").Items)
	requireStatus(t, http.StatusNotFound, shop, http.MethodGet, path, nil)
	requireStatus(t, http.StatusNotFound, shop, http.MethodPut, path+"/resolve", nil)

	requireStatus(t, http.StatusOK, admin, http.MethodPut, path+"/resolve", nil)
	require.Empty(t, getData[dto.ListChatReportsResponse](t, admin, "/api/chats/_reports").Items)
	resolved := getData[dto.ListChatReportsResponse](t, admin, "/api/chats/_reports?resolved=true").Items
	require.Len(t, resolved, 1)
	require.NotNil(t, resolved[0].ResolvedAt)
	createdID(t, buyer, reportShop, report)
}

// TestChatSignal waits on an open connection for a new message and for its receipt.
func TestChatSignal(t *testing.T) {
	shop, _, _ := seedShop(t)
	buyer := otherUser(t, "buyer")
	shopID, buyerID := userIDOf(t, shop), userIDOf(t, buyer)
	url := "ws" + strings.TrimPrefix(e2eBaseURL(), "http") + "/api/chats/_ws"
	dial := func(token, origin string) (*websocket.Conn, int) {
		conn, res, err := websocket.DefaultDialer.Dial(url, http.Header{"Origin": {origin}, "Cookie": {"access_token=" + token}})
		if err != nil {
			require.NotNil(t, res, err)
			return nil, res.StatusCode
		}
		t.Cleanup(func() { _ = conn.Close() })
		return conn, res.StatusCode
	}
	const web = "http://localhost:5173"
	_, status := dial("", web)
	require.Equal(t, http.StatusUnauthorized, status)
	conn, status := dial(buyer, "http://evil.example")
	require.Nil(t, conn)
	require.NotEqual(t, http.StatusSwitchingProtocols, status)

	shopPage, status := dial(shop, web)
	require.Equal(t, http.StatusSwitchingProtocols, status)
	buyerPage, _ := dial(buyer, web)
	signal := func(page *websocket.Conn) {
		t.Helper()
		require.NoError(t, page.SetReadDeadline(time.Now().Add(2*time.Second)))
		_, data, err := page.ReadMessage()
		require.NoError(t, err)
		require.JSONEq(t, `{"type":"chat"}`, string(data))
	}
	sent := createdID(t, buyer, "/api/chats", message(shopID, "secret", "a"))
	signal(shopPage)
	signal(buyerPage)
	requireStatus(t, http.StatusOK, shop, http.MethodPut, fmt.Sprintf("/api/chats/%d/read", buyerID), dto.MarkChatReadRequest{UpToID: sent})
	signal(buyerPage)

	requireStatus(t, http.StatusOK, adminToken(t), http.MethodPut, fmt.Sprintf("/api/users/%d/ban", shopID), dto.BanUserRequest{Reason: "fraud"})
	require.NoError(t, shopPage.SetReadDeadline(time.Now().Add(45*time.Second)))
	for {
		_, _, err := shopPage.ReadMessage()
		if err != nil {
			require.True(t, websocket.IsCloseError(err, websocket.ClosePolicyViolation), err)
			break
		}
	}
}
