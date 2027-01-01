package e2etest

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/stretchr/testify/require"
)

// TestBundleDealEdit changes a planned, a running and an ended deal.
func TestBundleDealEdit(t *testing.T) {
	s := seedTwoShops(t)
	var mug, lamp int64
	require.NoError(t, db.Raw("select product_id from product_variants where id = ?", s.mug).Scan(&mug).Error)
	require.NoError(t, db.Raw("select product_id from product_variants where id = ?", s.lamp).Scan(&lamp).Error)
	cup := createdID(t, s.rival, "/api/products", dto.CreateProductRequest{Name: "Cup", Slug: "cup", CategoryID: categoryOf(t, mug), Status: "active"})
	now := time.Now().Truncate(time.Second)
	hour := func(n int) time.Time { return now.Add(time.Duration(n) * time.Hour) }
	deals := func() []dto.BundleDealResponse {
		return getData[dto.ListBundleDealsResponse](t, s.rival, "/api/bundle-deals").Items
	}
	plan := dto.CreateBundleDealRequest{Name: "Plan", MinQuantity: 2, Percent: 10, StartsAt: hour(1), EndsAt: hour(2), ProductIDs: []int64{mug}}
	requireStatus(t, http.StatusOK, s.rival, http.MethodPost, "/api/bundle-deals", plan)
	id := deals()[0].ID
	path := fmt.Sprintf("/api/bundle-deals/%d", id)
	put := func(want int, req dto.CreateBundleDealRequest) {
		t.Helper()
		requireStatus(t, want, s.rival, http.MethodPut, path, req)
	}

	requireStatus(t, http.StatusNotFound, s.owner, http.MethodPut, path, plan)
	requireStatus(t, http.StatusNotFound, s.rival, http.MethodPut, "/api/bundle-deals/999999999", plan)
	stolen, empty, past := plan, plan, plan
	stolen.ProductIDs, empty.ProductIDs = []int64{mug, lamp}, nil
	past.StartsAt, past.EndsAt = hour(-2), hour(-1)
	put(http.StatusForbidden, stolen)
	put(http.StatusBadRequest, empty)
	put(http.StatusBadRequest, past)

	other := plan
	other.ProductIDs, other.StartsAt, other.EndsAt = []int64{cup}, hour(3), hour(5)
	requireStatus(t, http.StatusOK, s.rival, http.MethodPost, "/api/bundle-deals", other)
	running := dto.CreateBundleDealRequest{Name: "Runs", MinQuantity: 3, Percent: 20, StartsAt: hour(-1), EndsAt: hour(4), ProductIDs: []int64{cup, mug}}
	put(http.StatusConflict, running)
	running.EndsAt = hour(3)
	put(http.StatusOK, running)
	saved := deals()[1]
	require.Equal(t, []any{id, "Runs", int64(3), int64(20), 2}, []any{saved.ID, saved.Name, saved.MinQuantity, saved.Percent, len(saved.Products)})
	require.True(t, saved.StartsAt.Equal(hour(-1)) && saved.EndsAt.Equal(hour(3)))

	for _, change := range []func(*dto.CreateBundleDealRequest){
		func(r *dto.CreateBundleDealRequest) { r.Percent = 5 },
		func(r *dto.CreateBundleDealRequest) { r.MinQuantity = 4 },
		func(r *dto.CreateBundleDealRequest) { r.StartsAt = now },
		func(r *dto.CreateBundleDealRequest) { r.EndsAt = hour(3).Add(time.Minute); r.ProductIDs = []int64{mug} },
	} {
		wrong := running
		change(&wrong)
		put(http.StatusConflict, wrong)
	}
	running.Name, running.EndsAt, running.ProductIDs = "Short", hour(2), []int64{cup}
	put(http.StatusOK, running)
	require.Empty(t, getData[dto.ListBundleDealsResponse](t, s.buyer, fmt.Sprintf("/api/products/%d/bundle-deals", mug)).Items)
	require.Equal(t, "Short", getData[dto.ListBundleDealsResponse](t, s.buyer, fmt.Sprintf("/api/products/%d/bundle-deals", cup)).Items[0].Name)

	require.NoError(t, db.Exec("update bundle_deals set ends_at = now() - interval '1 second' where id = ?", id).Error)
	put(http.StatusConflict, running)
}

// TestBundleDeal buys products of a deal together with a voucher and a flash sale.
func TestBundleDeal(t *testing.T) {
	s := seedTwoShops(t)
	var mugs int64
	require.NoError(t, db.Raw("select product_id from product_variants where id = ?", s.mug).Scan(&mugs).Error)
	path := fmt.Sprintf("/api/products/%d/bundle-deals", mugs)
	now := time.Now()
	deal := dto.CreateBundleDealRequest{Name: "Two mugs", MinQuantity: 2, Percent: 10, StartsAt: now.Add(-time.Minute), EndsAt: now.Add(time.Hour), ProductIDs: []int64{mugs}}
	later, single, ended := deal, deal, deal
	later.StartsAt, later.EndsAt = deal.EndsAt, deal.EndsAt.Add(time.Hour)
	single.MinQuantity = 1
	ended.StartsAt, ended.EndsAt = now.Add(-2*time.Hour), now.Add(-time.Hour)

	requireStatus(t, http.StatusForbidden, s.owner, http.MethodPost, "/api/bundle-deals", deal)
	requireStatus(t, http.StatusBadRequest, s.rival, http.MethodPost, "/api/bundle-deals", single)
	requireStatus(t, http.StatusBadRequest, s.rival, http.MethodPost, "/api/bundle-deals", ended)
	requireStatus(t, http.StatusOK, s.rival, http.MethodPost, "/api/bundle-deals", deal)
	requireStatus(t, http.StatusConflict, s.rival, http.MethodPost, "/api/bundle-deals", deal)
	requireStatus(t, http.StatusOK, s.rival, http.MethodPost, "/api/bundle-deals", later)
	require.Len(t, getData[dto.ListBundleDealsResponse](t, s.rival, "/api/bundle-deals").Items, 2)
	require.Empty(t, getData[dto.ListBundleDealsResponse](t, s.owner, "/api/bundle-deals").Items)
	running := getData[dto.ListBundleDealsResponse](t, s.buyer, path).Items
	require.Len(t, running, 1)
	require.Equal(t, "Mug", running[0].Products[0].Name)

	createdID(t, s.buyer, "/api/cart/items", dto.AddCartItemRequest{VariantID: s.lamp, Quantity: 1})
	mug := createdID(t, s.buyer, "/api/cart/items", dto.AddCartItemRequest{VariantID: s.mug, Quantity: 1})
	require.Zero(t, getData[dto.CartResponse](t, s.buyer, "/api/cart").BundleDiscount, "one mug is not enough")
	requireStatus(t, http.StatusOK, s.buyer, http.MethodPut, fmt.Sprintf("/api/cart/items/%d", mug), dto.UpdateCartItemRequest{Quantity: 2})
	cart := getData[dto.CartResponse](t, s.buyer, "/api/cart")
	require.Equal(t, []int64{1000, 10000}, []int64{cart.BundleDiscount, cart.Total})

	createdID(t, s.rival, "/api/vouchers", dto.CreateVoucherRequest{Code: "MUG10", DiscountType: "percent", DiscountValue: 10, MinSpend: 9000, ExpiresAt: now.Add(time.Hour)})
	createdID(t, s.rival, "/api/vouchers", dto.CreateVoucherRequest{Code: "MUGMORE", DiscountType: "percent", DiscountValue: 10, MinSpend: 9001, ExpiresAt: now.Add(time.Hour)})
	requireStatus(t, http.StatusBadRequest, s.buyer, http.MethodPost, "/api/orders", dto.CreateOrderRequest{AddressID: s.address, VoucherCode: "MUGMORE"})
	quote := postData[dto.CartPreviewResponse](t, s.buyer, "/api/cart/preview", dto.CartPreviewRequest{AddressID: s.address, VoucherCode: "MUG10"})
	placed := placeOrder(t, s.buyer, dto.CreateOrderRequest{AddressID: s.address, VoucherCode: "MUG10"})
	require.Equal(t, []int64{11000, 1000, 900}, []int64{placed.Subtotal, placed.BundleDiscount, placed.DiscountAmount})
	require.Equal(t, 11000-1000-900+placed.ShippingCost, placed.Total)
	require.Equal(t, []int64{placed.BundleDiscount, placed.DiscountAmount, placed.Total}, []int64{quote.BundleDiscount, quote.DiscountAmount, quote.Total}, "the buyer pays the price that the checkout showed")
	for _, order := range placed.Orders {
		require.Equal(t, order.Subtotal-order.BundleDiscount-order.DiscountAmount, order.SellerAmount, "the shop pays for its deal and its voucher")
	}

	createdID(t, s.rival, "/api/flash-sales", dto.CreateFlashSaleRequest{Name: "Flash", StartsAt: now.Add(-time.Minute), EndsAt: now.Add(time.Hour), Variants: []dto.FlashSaleVariantRequest{{VariantID: s.mug, FlashPrice: 100, FlashStock: 1}}})
	mug = createdID(t, s.buyer, "/api/cart/items", dto.AddCartItemRequest{VariantID: s.mug, Quantity: 2})
	require.Zero(t, getData[dto.CartResponse](t, s.buyer, "/api/cart").BundleDiscount, "a unit at the flash price does not count")
	requireStatus(t, http.StatusOK, s.buyer, http.MethodPut, fmt.Sprintf("/api/cart/items/%d", mug), dto.UpdateCartItemRequest{Quantity: 3})
	quote = postData[dto.CartPreviewResponse](t, s.buyer, "/api/cart/preview", dto.CartPreviewRequest{AddressID: s.address})
	placed = placeOrder(t, s.buyer, dto.CreateOrderRequest{AddressID: s.address})
	require.Equal(t, []int64{10100, 1000, quote.Total}, []int64{placed.Subtotal, placed.BundleDiscount, placed.Total})

	stop := fmt.Sprintf("/api/bundle-deals/%d", running[0].ID)
	requireStatus(t, http.StatusNotFound, s.owner, http.MethodDelete, stop, nil)
	requireStatus(t, http.StatusOK, s.rival, http.MethodDelete, stop, nil)
	require.Empty(t, getData[dto.ListBundleDealsResponse](t, s.buyer, path).Items)
	createdID(t, s.buyer, "/api/cart/items", dto.AddCartItemRequest{VariantID: s.mug, Quantity: 5})
	require.Zero(t, placeOrder(t, s.buyer, dto.CreateOrderRequest{AddressID: s.address}).BundleDiscount)
}
