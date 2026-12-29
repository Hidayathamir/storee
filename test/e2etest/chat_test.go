package e2etest

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"testing"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/internal/inbound/http/response"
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
