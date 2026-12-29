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

func otherUser(t *testing.T, username string) string {
	t.Helper()
	registerUser(t, username, defaultUserPassword, username)
	return loginUser(t, username, defaultUserPassword)
}

func requireStatus(t *testing.T, want int, token, method, path string, body any) {
	t.Helper()
	status, data := doProductRequest(t, token, method, path, body)
	require.Equal(t, want, status, "%s %s: %s", method, path, data)
}

// TestOnlyTheOwnerManagesAShop sends every seller write as another seller, then as an admin.
func TestOnlyTheOwnerManagesAShop(t *testing.T) {
	owner, _, productID := seedShop(t)
	buyer, addressID := seedBuyer(t)
	variantID := addVariant(t, owner, productID, "LAMP", 100, 10)
	expires := time.Now().Add(time.Hour)
	voucher := dto.CreateVoucherRequest{Code: "SHOP", DiscountType: "amount", DiscountValue: 10, ExpiresAt: expires}
	voucherID := createdID(t, owner, "/api/vouchers", voucher)
	sale := dto.CreateFlashSaleRequest{
		Name: "Sale", StartsAt: time.Now().Add(-time.Hour), EndsAt: expires,
		Variants: []dto.FlashSaleVariantRequest{{VariantID: variantID, FlashPrice: 80, FlashStock: 5}},
	}
	saleID := createdID(t, owner, "/api/flash-sales", sale)
	createdID(t, buyer, "/api/cart/items", dto.AddCartItemRequest{VariantID: variantID, Quantity: 1})
	orderID := placeOrder(t, buyer, dto.CreateOrderRequest{AddressID: addressID}).Orders[0].ID
	require.NoError(t, db.Exec("update orders set status = 'paid' where id = ?", orderID).Error)

	product := dto.UpdateProductRequest{Name: "Taken", Slug: "taken", CategoryID: categoryOf(t, productID), Status: "active"}
	writes := []struct {
		method, path string
		body         any
	}{
		{http.MethodPut, fmt.Sprintf("/api/products/%d", productID), product},
		{http.MethodPost, fmt.Sprintf("/api/products/%d/variants", productID), dto.CreateProductVariantRequest{SKU: "NEW", Price: 1, Stock: 1}},
		{http.MethodPut, fmt.Sprintf("/api/variants/%d", variantID), dto.UpdateProductVariantRequest{SKU: "LAMP2", Price: 90}},
		{http.MethodPut, fmt.Sprintf("/api/vouchers/%d", voucherID), dto.UpdateVoucherRequest{Code: "SHOP2", DiscountType: "amount", DiscountValue: 5, ExpiresAt: expires}},
		{http.MethodDelete, fmt.Sprintf("/api/vouchers/%d", voucherID), nil},
		{http.MethodPut, fmt.Sprintf("/api/flash-sales/%d", saleID), dto.UpdateFlashSaleRequest{Name: "S2", StartsAt: sale.StartsAt, EndsAt: expires}},
		{http.MethodDelete, fmt.Sprintf("/api/flash-sales/%d", saleID), nil},
		{http.MethodPost, fmt.Sprintf("/api/orders/%d/shipments", orderID), dto.CreateShipmentRequest{Courier: "jne", TrackingNumber: "T-1"}},
		{http.MethodDelete, fmt.Sprintf("/api/variants/%d", variantID), nil},
		{http.MethodDelete, fmt.Sprintf("/api/products/%d", productID), nil},
	}
	rival := otherUser(t, "rival")
	for _, w := range writes {
		requireStatus(t, http.StatusForbidden, rival, w.method, w.path, w.body)
	}
	requireStatus(t, http.StatusForbidden, rival, http.MethodPost, "/api/flash-sales", sale)
	requireStatus(t, http.StatusForbidden, rival, http.MethodPost, "/api/categories", categoryRequest("Mine", "mine", nil))
	requireStatus(t, http.StatusForbidden, rival, http.MethodPost, "/api/products/_reindex", nil)

	admin := adminToken(t)
	for _, w := range writes {
		requireStatus(t, http.StatusOK, admin, w.method, w.path, w.body)
	}
}

func categoryOf(t *testing.T, productID int64) int64 {
	t.Helper()
	var id int64
	require.NoError(t, db.Raw("select category_id from products where id = ?", productID).Scan(&id).Error)
	return id
}

func TestDraftProductIsHiddenAndCannotBeBought(t *testing.T) {
	owner, _, productID := seedShop(t)
	buyer := otherUser(t, "buyer")
	addressID := createdID(t, buyer, "/api/addresses", addressRequest("Bob", "home", true))
	variantID := addVariant(t, owner, productID, "LAMP", 100, 10)
	createdID(t, buyer, "/api/cart/items", dto.AddCartItemRequest{VariantID: variantID, Quantity: 1})

	path := fmt.Sprintf("/api/products/%d", productID)
	requireStatus(t, http.StatusOK, buyer, http.MethodPost, path+"/wishlist", nil)
	requireStatus(t, http.StatusOK, owner, http.MethodPut, path, dto.UpdateProductRequest{Name: "Quokka Lamp", Slug: "quokka-lamp", CategoryID: categoryOf(t, productID), Status: "draft"})
	WaitForAsyncEventsToDrain()

	requireStatus(t, http.StatusNotFound, buyer, http.MethodGet, path, nil)
	requireStatus(t, http.StatusNotFound, buyer, http.MethodGet, path+"/variants", nil)
	requireStatus(t, http.StatusNotFound, buyer, http.MethodGet, path+"/reviews", nil)
	requireStatus(t, http.StatusNotFound, buyer, http.MethodGet, path+"/wishlist/status", nil)
	requireStatus(t, http.StatusNotFound, buyer, http.MethodPost, path+"/wishlist", nil)
	status, data := doProductRequest(t, buyer, http.MethodGet, "/api/wishlist", nil)
	require.Equal(t, http.StatusOK, status, string(data))
	wishlist := response.WebResponse[dto.ListWishlistResponse]{}
	require.NoError(t, json.Unmarshal(data, &wishlist))
	require.Len(t, wishlist.Data.Items, 1)
	require.Nil(t, wishlist.Data.Items[0].Product, "a wishlist must not show a draft")
	requireStatus(t, http.StatusOK, owner, http.MethodGet, path, nil)
	shop := fmt.Sprintf("?seller_id=%d", GetFirstUser(t).ID)
	require.Empty(t, listProducts(t, buyer, shop+"&status=draft").Items)
	require.Len(t, listProducts(t, owner, shop+"&status=draft").Items, 1)
	require.NotContains(t, searchIDs(searchProducts(t, buyer, shop+"&q=quokka").Items), productID)
	require.Contains(t, searchIDs(searchProducts(t, owner, shop+"&q=quokka").Items), productID)

	cart := getCart(t, buyer)
	require.Len(t, cart.Items, 1)
	require.True(t, cart.Items[0].Unavailable)
	requireStatus(t, http.StatusConflict, buyer, http.MethodPost, "/api/orders", dto.CreateOrderRequest{AddressID: addressID})
	requireStatus(t, http.StatusNotFound, buyer, http.MethodPost, "/api/cart/items", dto.AddCartItemRequest{VariantID: variantID, Quantity: 1})
}

// TestShopVoucher proves that a shop voucher discounts only that shop's items,
// and that one buyer can use it once until the order is cancelled.
func TestShopVoucher(t *testing.T) {
	owner, _, productID := seedShop(t)
	rival, buyer := otherUser(t, "rival"), otherUser(t, "buyer")
	addressID := createdID(t, buyer, "/api/addresses", addressRequest("Bob", "home", true))
	rivalProduct := createdID(t, rival, "/api/products", dto.CreateProductRequest{Name: "Mug", Slug: "mug", CategoryID: categoryOf(t, productID), Status: "active"})
	lamp := addVariant(t, owner, productID, "LAMP", 1000, 10)
	mug := addVariant(t, rival, rivalProduct, "MUG", 5000, 10)
	createdID(t, owner, "/api/vouchers", dto.CreateVoucherRequest{Code: "LAMP10", DiscountType: "percent", DiscountValue: 10, ExpiresAt: time.Now().Add(time.Hour)})
	order := dto.CreateOrderRequest{AddressID: addressID, VoucherCode: "LAMP10"}

	createdID(t, buyer, "/api/cart/items", dto.AddCartItemRequest{VariantID: mug, Quantity: 1})
	requireStatus(t, http.StatusBadRequest, buyer, http.MethodPost, "/api/orders", order)

	createdID(t, buyer, "/api/cart/items", dto.AddCartItemRequest{VariantID: lamp, Quantity: 1})
	placed := placeOrder(t, buyer, order)
	require.Equal(t, []int64{6000, 100, 24000, 29900}, []int64{placed.Subtotal, placed.DiscountAmount, placed.ShippingCost, placed.Total})
	for _, o := range placed.Orders {
		require.Equal(t, o.Items[0].VariantID == lamp, o.DiscountAmount == 100, "only the shop of the voucher gives the discount")
	}

	createdID(t, buyer, "/api/cart/items", dto.AddCartItemRequest{VariantID: lamp, Quantity: 1})
	requireStatus(t, http.StatusConflict, buyer, http.MethodPost, "/api/cart/preview", dto.CartPreviewRequest{VoucherCode: "LAMP10"})
	requireStatus(t, http.StatusConflict, buyer, http.MethodPost, "/api/orders", order)
	requireStatus(t, http.StatusOK, buyer, http.MethodPost, fmt.Sprintf("/api/orders/%d/cancel", placed.Orders[0].ID), nil)
	requireStatus(t, http.StatusOK, buyer, http.MethodPost, "/api/orders", order)
}

// TestSimultaneousCheckoutsUseAVoucherOnce lets one buyer fill the cart between
// two checkouts that run at the same time.
func TestSimultaneousCheckoutsUseAVoucherOnce(t *testing.T) {
	owner, _, productID := seedShop(t)
	buyer := otherUser(t, "buyer")
	addressID := createdID(t, buyer, "/api/addresses", addressRequest("Bob", "home", true))
	variantID := addVariant(t, owner, productID, "LAMP", 1000, 1000)
	createdID(t, owner, "/api/vouchers", dto.CreateVoucherRequest{Code: "ONCE", DiscountType: "amount", DiscountValue: 10, ExpiresAt: time.Now().Add(time.Hour)})

	wg := sync.WaitGroup{}
	for range 4 {
		wg.Go(func() {
			for range 5 {
				_, _, _ = rawCancelExpiryRequest(buyer, http.MethodPost, "/api/cart/items", dto.AddCartItemRequest{VariantID: variantID, Quantity: 1})
				_, _, _ = rawCancelExpiryRequest(buyer, http.MethodPost, "/api/orders", dto.CreateOrderRequest{AddressID: addressID, VoucherCode: "ONCE"})
			}
		})
	}
	wg.Wait()
	var used int64
	require.NoError(t, db.Raw("select count(*) from orders where voucher_code = 'ONCE'").Scan(&used).Error)
	require.Equal(t, int64(1), used)
}
