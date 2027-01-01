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

// twoShops gives a buyer with one item of each of two shops for sale.
type twoShops struct {
	owner, rival, buyer string
	lamp, mug           int64
	address             int64
}

func seedTwoShops(t *testing.T) twoShops {
	t.Helper()
	owner, _, productID := seedShop(t)
	s := twoShops{owner: owner, rival: otherUser(t, "rival"), buyer: otherUser(t, "buyer")}
	s.address = createdID(t, s.buyer, "/api/addresses", addressRequest("Bob", "home", true))
	mugs := createdID(t, s.rival, "/api/products", dto.CreateProductRequest{Name: "Mug", Slug: "mug", CategoryID: categoryOf(t, productID), Status: "active"})
	s.lamp = addVariant(t, s.owner, productID, "LAMP", 1000, 50)
	s.mug = addVariant(t, s.rival, mugs, "MUG", 5000, 50)
	return s
}

// checkout buys two lamps and one mug. It returns the lamp order and the mug order.
func (s twoShops) checkout(t *testing.T, voucher string) (placed dto.CheckoutResponse, lamp, mug dto.OrderResponse) {
	t.Helper()
	createdID(t, s.buyer, "/api/cart/items", dto.AddCartItemRequest{VariantID: s.lamp, Quantity: 2})
	createdID(t, s.buyer, "/api/cart/items", dto.AddCartItemRequest{VariantID: s.mug, Quantity: 1})
	placed = placeOrder(t, s.buyer, dto.CreateOrderRequest{AddressID: s.address, VoucherCode: voucher})
	require.Len(t, placed.Orders, 2, "one order per shop")
	lamp, mug = placed.Orders[0], placed.Orders[1]
	if lamp.Items[0].VariantID != s.lamp {
		lamp, mug = mug, lamp
	}
	return placed, lamp, mug
}

func sellerOrders(t *testing.T, token string) []dto.OrderResponse {
	t.Helper()
	status, data := doOrderRequest(t, token, http.MethodGet, "/api/users/_current", nil)
	require.Equal(t, http.StatusOK, status, string(data))
	me := response.WebResponse[dto.UserResponse]{}
	require.NoError(t, json.Unmarshal(data, &me))
	status, data = doOrderRequest(t, token, http.MethodGet, fmt.Sprintf("/api/orders?seller_id=%d", me.Data.ID), nil)
	require.Equal(t, http.StatusOK, status, string(data))
	list := response.WebResponse[dto.ListOrdersResponse]{}
	require.NoError(t, json.Unmarshal(data, &list))
	return list.Data.Items
}

func stockOf(t *testing.T, variantID int64) (stock int64) {
	t.Helper()
	require.NoError(t, db.Raw("select stock from product_variants where id = ?", variantID).Scan(&stock).Error)
	return stock
}

// TestOnePaymentCoversOneOrderPerShop follows one checkout at two shops: one
// voucher use, one payment, and then each seller ships only their own order.
func TestOnePaymentCoversOneOrderPerShop(t *testing.T) {
	s := seedTwoShops(t)
	createdID(t, adminToken(t), "/api/vouchers", dto.CreateVoucherRequest{Code: "ALL700", DiscountType: "amount", DiscountValue: 700, ExpiresAt: time.Now().Add(time.Hour)})
	placed, lamp, mug := s.checkout(t, "ALL700")
	require.Equal(t, []int64{25800, 16500, 42300}, []int64{lamp.Total, mug.Total, placed.Total})
	var used int64
	require.NoError(t, db.Raw("select used_count from vouchers where code = 'ALL700'").Scan(&used).Error)
	require.Equal(t, int64(1), used)

	for _, order := range sellerOrders(t, s.owner) {
		require.Equal(t, lamp.ID, order.ID, "a seller sees only their own order")
		require.Nil(t, order.DeliveryAddress, "the address is hidden until payment")
		require.Nil(t, order.Checkout, "a seller must not see the buyer's other orders")
	}
	require.Nil(t, getOrder(t, s.owner, lamp.ID).DeliveryAddress, "the address is hidden until payment")

	status, data := doPaymentRequest(t, s.buyer, http.MethodPost, fmt.Sprintf("/api/orders/%d/pay", mug.ID), dto.CreatePaymentRequest{Method: "mock_card"})
	require.Equal(t, http.StatusOK, status, string(data))
	payment := response.WebResponse[dto.PaymentResponse]{}
	require.NoError(t, json.Unmarshal(data, &payment))
	require.Equal(t, int64(42300), payment.Data.Amount)
	status, data = doPaymentRequest(t, s.buyer, http.MethodPost, fmt.Sprintf("/api/orders/%d/pay", lamp.ID), dto.CreatePaymentRequest{Method: "mock_card"})
	require.Equal(t, http.StatusOK, status, string(data))
	again := response.WebResponse[dto.PaymentResponse]{}
	require.NoError(t, json.Unmarshal(data, &again))
	require.Equal(t, payment.Data.ID, again.Data.ID, "both orders have the same payment")
	status, data = doPaymentRequest(t, s.buyer, http.MethodPost, payment.Data.PaymentURL, nil)
	require.Equal(t, http.StatusOK, status, string(data))

	for _, order := range []dto.OrderResponse{lamp, mug} {
		got := getOrder(t, s.buyer, order.ID)
		require.Equal(t, "paid", got.Status)
		require.ElementsMatch(t, []int64{lamp.ID, mug.ID}, got.Checkout.OrderIDs)
		require.Equal(t, int64(42300), got.Checkout.Total)
		require.NotNil(t, got.Seller)
	}

	requireStatus(t, http.StatusOK, s.buyer, http.MethodPut, fmt.Sprintf("/api/addresses/%d", s.address), addressRequest("Moved", "home", true))
	address := getOrder(t, s.owner, lamp.ID).DeliveryAddress
	require.NotNil(t, address, "the seller needs the address to ship")
	require.Equal(t, "Bob", address.RecipientName, "a later edit must not change the order")
	requireStatus(t, http.StatusNotFound, s.owner, http.MethodGet, fmt.Sprintf("/api/orders/%d", mug.ID), nil)
	requireStatus(t, http.StatusNotFound, s.owner, http.MethodGet, fmt.Sprintf("/api/orders/%d/shipment", mug.ID), nil)
	shipment := dto.CreateShipmentRequest{Courier: "JNE", TrackingNumber: "T1"}
	requireStatus(t, http.StatusForbidden, s.owner, http.MethodPost, fmt.Sprintf("/api/orders/%d/shipments", mug.ID), shipment)
	requireStatus(t, http.StatusOK, s.owner, http.MethodPost, fmt.Sprintf("/api/orders/%d/shipments", lamp.ID), shipment)
	requireStatus(t, http.StatusOK, s.owner, http.MethodGet, fmt.Sprintf("/api/orders/%d/shipment", lamp.ID), nil)
	require.Equal(t, "shipped", getOrder(t, s.buyer, lamp.ID).Status)
	require.Equal(t, "paid", getOrder(t, s.buyer, mug.ID).Status, "the other shop did not ship")
	requireStatus(t, http.StatusOK, s.buyer, http.MethodPost, fmt.Sprintf("/api/orders/%d/complete", lamp.ID), nil)
	require.Equal(t, "completed", getOrder(t, s.owner, lamp.ID).Status)
}

// TestCancelAndExpiryCoverTheWholeCheckout proves that unpaid orders of one
// checkout end together and give everything back one time.
func TestCancelAndExpiryCoverTheWholeCheckout(t *testing.T) {
	s := seedTwoShops(t)
	createdID(t, adminToken(t), "/api/vouchers", dto.CreateVoucherRequest{Code: "ALL700", DiscountType: "amount", DiscountValue: 700, UsageLimit: 5, ExpiresAt: time.Now().Add(time.Hour)})
	requireReturned := func() {
		t.Helper()
		require.Equal(t, []int64{50, 50}, []int64{stockOf(t, s.lamp), stockOf(t, s.mug)})
		var used int64
		require.NoError(t, db.Raw("select used_count from vouchers where code = 'ALL700'").Scan(&used).Error)
		require.Zero(t, used)
	}

	_, lamp, mug := s.checkout(t, "ALL700")
	require.Equal(t, []int64{48, 49}, []int64{stockOf(t, s.lamp), stockOf(t, s.mug)})
	requireStatus(t, http.StatusOK, s.buyer, http.MethodPost, fmt.Sprintf("/api/orders/%d/cancel", mug.ID), nil)
	require.Equal(t, "cancelled", getOrder(t, s.buyer, lamp.ID).Status)
	requireStatus(t, http.StatusConflict, s.buyer, http.MethodPost, fmt.Sprintf("/api/orders/%d/cancel", lamp.ID), nil)
	requireReturned()

	placed, lamp, mug := s.checkout(t, "ALL700")
	require.NoError(t, db.Exec("update orders set expires_at = now() - interval '1 minute' where checkout_id = ?", placed.ID).Error)
	require.Eventually(t, func() bool {
		return getOrder(t, s.buyer, lamp.ID).Status == "cancelled" && getOrder(t, s.buyer, mug.ID).Status == "cancelled"
	}, 75*time.Second, 2*time.Second)
	requireReturned()
}

// TestOneCheckoutIsOneVoucherUse buys at two shops with a voucher that one buyer
// can use twice.
func TestOneCheckoutIsOneVoucherUse(t *testing.T) {
	s := seedTwoShops(t)
	limit := int64(2)
	createdID(t, adminToken(t), "/api/vouchers", dto.CreateVoucherRequest{Code: "TWICE", DiscountType: "amount", DiscountValue: 700, PerUserLimit: &limit, ExpiresAt: time.Now().Add(time.Hour)})
	s.checkout(t, "TWICE")
	s.checkout(t, "TWICE")
	createdID(t, s.buyer, "/api/cart/items", dto.AddCartItemRequest{VariantID: s.lamp, Quantity: 1})
	requireStatus(t, http.StatusConflict, s.buyer, http.MethodPost, "/api/orders", dto.CreateOrderRequest{AddressID: s.address, VoucherCode: "TWICE"})
}

// TestPayAndCancelRaceAcrossOneCheckout confirms the payment while both orders
// are cancelled at the same time. All orders must end in one state.
func TestPayAndCancelRaceAcrossOneCheckout(t *testing.T) {
	s := seedTwoShops(t)
	for range 5 {
		before := []int64{stockOf(t, s.lamp), stockOf(t, s.mug)}
		_, lamp, mug := s.checkout(t, "")
		status, data := doPaymentRequest(t, s.buyer, http.MethodPost, fmt.Sprintf("/api/orders/%d/pay", lamp.ID), dto.CreatePaymentRequest{Method: "mock_card"})
		require.Equal(t, http.StatusOK, status, string(data))
		payment := response.WebResponse[dto.PaymentResponse]{}
		require.NoError(t, json.Unmarshal(data, &payment))

		wg := sync.WaitGroup{}
		statuses := make([]int, 3)
		for i, path := range []string{payment.Data.PaymentURL, fmt.Sprintf("/api/orders/%d/cancel", lamp.ID), fmt.Sprintf("/api/orders/%d/cancel", mug.ID)} {
			wg.Go(func() { statuses[i], _, _ = rawCancelExpiryRequest(s.buyer, http.MethodPost, path, nil) })
		}
		wg.Wait()
		require.Equal(t, http.StatusOK, statuses[0])

		got := getOrder(t, s.buyer, lamp.ID).Status
		// The reason the two orders can differ is because after the payment a cancel ends only its own order.
		ended := []string{got, getOrder(t, s.buyer, mug.ID).Status}
		after := []int64{stockOf(t, s.lamp), stockOf(t, s.mug)}
		for i, quantity := range []int64{2, 1} {
			if ended[i] == "cancelled" {
				require.Equal(t, before[i], after[i], "the stock comes back one time")
				require.Contains(t, statuses[1:], http.StatusOK)
				continue
			}
			require.Equal(t, "paid", ended[i])
			require.Equal(t, before[i]-quantity, after[i])
			require.Equal(t, http.StatusConflict, statuses[i+1])
		}
	}
}

// TestShippingCostPerShop follows the shipping cost from the preview to the refund.
// The buyer pays it, the seller does not get it, and the seller cannot change the courier.
func TestShippingCostPerShop(t *testing.T) {
	s := seedTwoShops(t)
	require.NoError(t, db.Exec("update products set weight_grams = 600 where name <> 'Mug'").Error)
	var owner int64
	require.NoError(t, db.Raw("select seller_id from products where name <> 'Mug'").Scan(&owner).Error)
	createdID(t, s.buyer, "/api/cart/items", dto.AddCartItemRequest{VariantID: s.lamp, Quantity: 2})
	createdID(t, s.buyer, "/api/cart/items", dto.AddCartItemRequest{VariantID: s.mug, Quantity: 1})
	choice := []dto.ShippingChoice{{SellerID: owner, Code: "sicepat_halu"}}

	status, data := doCartRequest(t, s.buyer, http.MethodPost, "/api/cart/preview", dto.CartPreviewRequest{AddressID: s.address, Shipping: choice})
	require.Equal(t, http.StatusOK, status, string(data))
	preview := response.WebResponse[dto.CartPreviewResponse]{}
	require.NoError(t, json.Unmarshal(data, &preview))
	require.Equal(t, []int64{7000, 30000, 37000}, []int64{preview.Data.Subtotal, preview.Data.ShippingCost, preview.Data.Total})
	require.Len(t, preview.Data.Shipping, 2)
	require.NotEmpty(t, preview.Data.Shipping[0].SellerName)
	requireStatus(t, http.StatusNotFound, s.owner, http.MethodPost, "/api/cart/preview", dto.CartPreviewRequest{AddressID: s.address})
	bad := []dto.ShippingChoice{{SellerID: owner, Code: "pigeon"}}
	requireStatus(t, http.StatusBadRequest, s.buyer, http.MethodPost, "/api/orders", dto.CreateOrderRequest{AddressID: s.address, Shipping: bad})

	placed := placeOrder(t, s.buyer, dto.CreateOrderRequest{AddressID: s.address, Shipping: choice})
	require.Equal(t, preview.Data.Total, placed.Total, "the buyer pays the price of the preview")
	lamp := placed.Orders[0]
	if lamp.Items[0].VariantID != s.lamp {
		lamp = placed.Orders[1]
	}
	require.Equal(t, []int64{20000, 18000, 2000}, []int64{lamp.Total, lamp.ShippingCost, lamp.SellerAmount})
	s.pay(t, lamp.ID)
	require.Equal(t, int64(2000), balanceOf(t, s.owner).Held, "the seller does not get the shipping cost")

	path := fmt.Sprintf("/api/orders/%d/shipments", lamp.ID)
	requireStatus(t, http.StatusBadRequest, s.owner, http.MethodPost, path, dto.CreateShipmentRequest{Courier: "JNE", TrackingNumber: "T1"})
	status, data = doShipmentRequest(t, s.owner, http.MethodPost, path, dto.CreateShipmentRequest{TrackingNumber: "T1"})
	require.Equal(t, http.StatusOK, status, string(data))
	shipment := response.WebResponse[dto.ShipmentResponse]{}
	require.NoError(t, json.Unmarshal(data, &shipment))
	require.Equal(t, []string{"SiCepat", "HALU"}, []string{shipment.Data.Courier, shipment.Data.Service})

	requireStatus(t, http.StatusOK, s.buyer, http.MethodPost, fmt.Sprintf("/api/orders/%d/return", lamp.ID), dto.RequestReturnRequest{Reason: "damaged"})
	requireStatus(t, http.StatusOK, s.owner, http.MethodPost, fmt.Sprintf("/api/orders/%d/return/approve", lamp.ID), nil)
	require.Equal(t, int64(20000), getOrder(t, s.buyer, lamp.ID).Refund.Amount, "a refund contains the shipping cost")
}

// TestCheckoutBuysOnlyTheChosenItems buys the mug and leaves the lamp in the cart.
func TestCheckoutBuysOnlyTheChosenItems(t *testing.T) {
	s := seedTwoShops(t)
	createdID(t, s.buyer, "/api/cart/items", dto.AddCartItemRequest{VariantID: s.lamp, Quantity: 2})
	mugItem := createdID(t, s.buyer, "/api/cart/items", dto.AddCartItemRequest{VariantID: s.mug, Quantity: 1})

	status, data := doOrderRequest(t, s.buyer, http.MethodPost, "/api/orders", dto.CreateOrderRequest{AddressID: s.address, ItemIDs: []int64{mugItem, 987654}})
	require.Equal(t, http.StatusConflict, status, string(data))

	placed := placeOrder(t, s.buyer, dto.CreateOrderRequest{AddressID: s.address, ItemIDs: []int64{mugItem}})
	require.Len(t, placed.Orders, 1)
	require.Equal(t, s.mug, placed.Orders[0].Items[0].VariantID)
	require.Equal(t, int64(50), stockOf(t, s.lamp))

	status, data = doOrderRequest(t, s.buyer, http.MethodGet, "/api/cart", nil)
	require.Equal(t, http.StatusOK, status, string(data))
	cart := response.WebResponse[dto.CartResponse]{}
	require.NoError(t, json.Unmarshal(data, &cart))
	require.Len(t, cart.Data.Items, 1)
	require.Equal(t, s.lamp, cart.Data.Items[0].VariantID)
	require.NotEmpty(t, cart.Data.Items[0].SellerName)

	status, data = doOrderRequest(t, s.buyer, http.MethodGet, fmt.Sprintf("/api/cart/vouchers?item_ids=%d", cart.Data.Items[0].ID), nil)
	require.Equal(t, http.StatusOK, status, string(data))
	status, _ = doOrderRequest(t, s.buyer, http.MethodGet, "/api/cart/vouchers?item_ids=x", nil)
	require.Equal(t, http.StatusBadRequest, status)
}

// TestBuyerPaysOnlyTheTotalThatTheySaw changes a price between the preview and the order.
func TestBuyerPaysOnlyTheTotalThatTheySaw(t *testing.T) {
	s := seedTwoShops(t)
	createdID(t, s.buyer, "/api/cart/items", dto.AddCartItemRequest{VariantID: s.lamp, Quantity: 2})
	createdID(t, s.buyer, "/api/cart/items", dto.AddCartItemRequest{VariantID: s.mug, Quantity: 1})
	seen := func() int64 {
		status, data := doOrderRequest(t, s.buyer, http.MethodPost, "/api/cart/preview", dto.CartPreviewRequest{AddressID: s.address})
		require.Equal(t, http.StatusOK, status, string(data))
		preview := response.WebResponse[dto.CartPreviewResponse]{}
		require.NoError(t, json.Unmarshal(data, &preview))
		return preview.Data.Total
	}
	total := seen()
	require.NoError(t, db.Exec("update product_variants set price = price + 500 where id = ?", s.lamp).Error)
	order := dto.CreateOrderRequest{AddressID: s.address, ExpectedTotal: &total}
	status, data := doOrderRequest(t, s.buyer, http.MethodPost, "/api/orders", order)
	require.Equal(t, http.StatusConflict, status, string(data))
	require.Contains(t, string(data), "price changed during checkout")
	require.Equal(t, int64(50), stockOf(t, s.lamp), "a refused order takes no stock")

	now := seen()
	require.Equal(t, total+1000, now, "the cart is still there, with the new price")
	order.ExpectedTotal = &now
	require.Equal(t, now, placeOrder(t, s.buyer, order).Total)
}
