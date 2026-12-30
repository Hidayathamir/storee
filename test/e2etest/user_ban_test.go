package e2etest

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/stretchr/testify/require"
)

// TestBanClosesTheShop bans a seller with an unpaid, a paid and a shipped order.
func TestBanClosesTheShop(t *testing.T) {
	s := seedTwoShops(t)
	admin := adminToken(t)
	ownerID := userIDOf(t, s.owner)
	ban := fmt.Sprintf("/api/users/%d/ban", ownerID)
	reason := dto.BanUserRequest{Reason: "sells fakes"}
	var productID int64
	require.NoError(t, db.Raw("select id from products where slug = 'quokka-lamp'").Scan(&productID).Error)
	product := fmt.Sprintf("/api/products/%d", productID)
	draft := createdID(t, s.owner, "/api/products", dto.CreateProductRequest{Name: "Draft", Slug: "draft", CategoryID: categoryOf(t, productID)})
	createdID(t, s.owner, "/api/cart/items", dto.AddCartItemRequest{VariantID: s.mug, Quantity: 1})
	ownPurchase := placeOrder(t, s.owner, dto.CreateOrderRequest{AddressID: createdID(t, s.owner, "/api/addresses", addressRequest("Alice", "office", false))}).Orders[0]
	pay(t, s.owner, ownPurchase.ID)

	shipped, _ := s.ship(t, "")
	_, paid, paidMug := s.checkout(t, "")
	s.pay(t, paid.ID)
	_, unpaid, _ := s.checkout(t, "")
	createdID(t, s.buyer, "/api/cart/items", dto.AddCartItemRequest{VariantID: s.lamp, Quantity: 1})

	for _, token := range []string{s.owner, s.buyer} {
		requireStatus(t, http.StatusForbidden, token, http.MethodPut, ban, reason)
		requireStatus(t, http.StatusForbidden, token, http.MethodDelete, ban, nil)
		requireStatus(t, http.StatusForbidden, token, http.MethodGet, "/api/users/_banned", nil)
	}
	requireStatus(t, http.StatusForbidden, admin, http.MethodPut, fmt.Sprintf("/api/users/%d/ban", userIDOf(t, admin)), reason)
	requireStatus(t, http.StatusBadRequest, admin, http.MethodPut, ban, dto.BanUserRequest{Reason: " "})
	requireStatus(t, http.StatusOK, admin, http.MethodPut, ban, reason)
	requireStatus(t, http.StatusConflict, admin, http.MethodPut, ban, reason)

	// Access ends, and the login shows the reason.
	requireStatus(t, http.StatusUnauthorized, s.owner, http.MethodGet, "/api/users/_current", nil)
	login := dto.LoginUserRequest{Username: defaultUsername, Password: defaultUserPassword}
	status, data := doProductRequest(t, "", http.MethodPost, "/api/users/_login", login)
	require.Equal(t, http.StatusForbidden, status)
	require.Contains(t, string(data), "sells fakes")
	require.True(t, getData[dto.SellerProfile](t, "", fmt.Sprintf("/api/users/%d", ownerID)).Banned)
	banned := getData[dto.ListBannedUsersResponse](t, admin, "/api/users/_banned").Items
	require.Len(t, banned, 1)
	require.Equal(t, []any{ownerID, "sells fakes"}, []any{banned[0].ID, banned[0].Reason})

	// The products are hidden, and nobody can buy them.
	WaitForAsyncEventsToDrain()
	requireStatus(t, http.StatusNotFound, s.buyer, http.MethodGet, product, nil)
	require.Empty(t, listProducts(t, s.buyer, fmt.Sprintf("?seller_id=%d", ownerID)).Items)
	require.NotContains(t, searchIDs(searchProducts(t, "", "?q=quokka").Items), productID)
	requireStatus(t, http.StatusConflict, s.buyer, http.MethodPost, "/api/orders", dto.CreateOrderRequest{AddressID: s.address})
	activate := dto.UpdateProductRequest{Name: "Quokka Lamp", Slug: "quokka-lamp", CategoryID: categoryOf(t, productID), Status: "active"}
	requireStatus(t, http.StatusOK, admin, http.MethodPut, product, activate)
	requireStatus(t, http.StatusNotFound, s.buyer, http.MethodGet, product, nil)

	// The worker refunds the paid order, also when the buyer pays after the ban.
	got := requireOrderStatusSoon(t, s.buyer, paid.ID, "cancelled")
	require.Equal(t, "shop_closed", got.Refund.Reason)
	require.Equal(t, paid.Total, got.Refund.Amount)
	s.pay(t, unpaid.ID)
	require.Equal(t, "shop_closed", requireOrderStatusSoon(t, s.buyer, unpaid.ID, "cancelled").Refund.Reason)
	require.Equal(t, int64(48), stockOf(t, s.lamp), "only the shipped lamps are gone")
	require.Equal(t, "paid", getOrder(t, s.buyer, paidMug.ID).Status, "the other shop goes on")
	require.Equal(t, "paid", getOrder(t, s.rival, ownPurchase.ID).Status, "the purchase of the banned user goes on")
	requireNotified(t, s.buyer, "order_shop_closed")

	// The shipped order goes on, and an admin decides its return.
	require.Equal(t, "shipped", getOrder(t, s.buyer, shipped.ID).Status)
	requireStatus(t, http.StatusOK, s.buyer, http.MethodPost, fmt.Sprintf("/api/orders/%d/return", shipped.ID), dto.RequestReturnRequest{Reason: "damaged"})
	requireOrderStatusSoon(t, s.buyer, shipped.ID, "return_disputed")
	requireNotified(t, s.buyer, "order_return_disputed")
	requireStatus(t, http.StatusBadRequest, admin, http.MethodPost, fmt.Sprintf("/api/orders/%d/return/reject", shipped.ID), nil)
	requireStatus(t, http.StatusOK, admin, http.MethodPost, fmt.Sprintf("/api/orders/%d/return/reject", shipped.ID), dto.DecideReturnRequest{Note: "The photo shows no damage"})
	require.Equal(t, "The photo shows no damage", getOrder(t, s.buyer, shipped.ID).Return.AdminNote)

	// The end of the ban brings the products back, but not the draft or the orders.
	for range 2 {
		requireStatus(t, http.StatusOK, admin, http.MethodDelete, ban, nil)
	}
	s.owner = loginUser(t, defaultUsername, defaultUserPassword)
	requireStatus(t, http.StatusOK, s.buyer, http.MethodGet, product, nil)
	requireStatus(t, http.StatusNotFound, s.buyer, http.MethodGet, fmt.Sprintf("/api/products/%d", draft), nil)
	WaitForAsyncEventsToDrain()
	require.Contains(t, searchIDs(searchProducts(t, "", "?q=quokka").Items), productID)
	require.Equal(t, "cancelled", getOrder(t, s.owner, paid.ID).Status)
	require.Empty(t, getData[dto.ListBannedUsersResponse](t, admin, "/api/users/_banned").Items)
}

// TestReportShowsTheBan lets an admin see that the reported user is already banned.
func TestReportShowsTheBan(t *testing.T) {
	shop, _, _ := seedShop(t)
	buyer, admin := otherUser(t, "buyer"), adminToken(t)
	shopID, buyerID := userIDOf(t, shop), userIDOf(t, buyer)
	createdID(t, buyer, "/api/chats", message(shopID, "hi", "1"))
	createdID(t, shop, "/api/chats", message(buyerID, "pay me outside", "1"))
	id := createdID(t, buyer, fmt.Sprintf("/api/chats/%d/reports", shopID), dto.CreateChatReportRequest{Reason: "fraud"})
	path := fmt.Sprintf("/api/chats/_reports/%d", id)
	require.False(t, getData[dto.ChatReportDetailResponse](t, admin, path).Report.ReportedBanned)
	requireStatus(t, http.StatusOK, admin, http.MethodPut, fmt.Sprintf("/api/users/%d/ban", shopID), dto.BanUserRequest{Reason: "fraud"})
	require.True(t, getData[dto.ChatReportDetailResponse](t, admin, path).Report.ReportedBanned)
}
