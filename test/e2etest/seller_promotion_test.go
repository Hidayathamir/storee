package e2etest

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/stretchr/testify/require"
)

// TestSellerVoucherRules proves the start, the maximum discount, the code and the changes
// of a voucher, and that visitors see the vouchers of a shop.
func TestSellerVoucherRules(t *testing.T) {
	s := seedTwoShops(t)
	now := time.Now()
	half := dto.CreateVoucherRequest{Code: "half50", DiscountType: "percent", DiscountValue: 50, MaxDiscount: 700, UsageLimit: 5, ExpiresAt: now.Add(time.Hour)}
	spaces, soon := half, half
	spaces.Code = "HALF 50"
	soon.Code, soon.StartsAt = "SOON", new(now.Add(30*time.Minute))
	requireStatus(t, http.StatusBadRequest, s.rival, http.MethodPost, "/api/vouchers", spaces)
	id := createdID(t, s.rival, "/api/vouchers", half)
	requireStatus(t, http.StatusConflict, s.owner, http.MethodPost, "/api/vouchers", half)
	createdID(t, s.rival, "/api/vouchers", soon)

	var shop int64
	require.NoError(t, db.Raw("select seller_id from vouchers where id = ?", id).Scan(&shop).Error)
	seen := getData[dto.ListVouchersResponse](t, "", fmt.Sprintf("/api/users/%d/vouchers", shop)).Items
	require.Len(t, seen, 1, "a visitor sees only the vouchers that work now")
	require.Equal(t, "HALF50", seen[0].Code)

	createdID(t, s.buyer, "/api/cart/items", dto.AddCartItemRequest{VariantID: s.mug, Quantity: 1})
	require.Len(t, getData[dto.ListCartVouchersResponse](t, s.buyer, "/api/cart/vouchers").Items, 1)
	requireStatus(t, http.StatusBadRequest, s.buyer, http.MethodPost, "/api/orders", dto.CreateOrderRequest{AddressID: s.address, VoucherCode: "SOON"})
	placed := placeOrder(t, s.buyer, dto.CreateOrderRequest{AddressID: s.address, VoucherCode: "half50"})
	require.Equal(t, int64(700), placed.DiscountAmount, "the maximum counts, and the case of the code does not")

	change := dto.UpdateVoucherRequest{Code: "HALF50", DiscountType: "percent", DiscountValue: 50, MaxDiscount: 700, UsageLimit: 9, ExpiresAt: now.Add(48 * time.Hour)}
	path := fmt.Sprintf("/api/vouchers/%d", id)
	requireStatus(t, http.StatusOK, s.rival, http.MethodPut, path, change)
	change.DiscountValue = 10
	requireStatus(t, http.StatusConflict, s.rival, http.MethodPut, path, change)
}

// TestFlashSaleRules proves that a variant is in one sale at a time, and that a sold out
// sale shows the normal price again.
func TestFlashSaleRules(t *testing.T) {
	s := seedTwoShops(t)
	now := time.Now()
	sale := dto.CreateFlashSaleRequest{Name: "Flash", StartsAt: now.Add(-time.Minute), EndsAt: now.Add(time.Hour), Variants: []dto.FlashSaleVariantRequest{{VariantID: s.mug, FlashPrice: 100, FlashStock: 1}}}
	free, ended, later := sale, sale, sale
	free.Variants = []dto.FlashSaleVariantRequest{{VariantID: s.mug, FlashPrice: 0, FlashStock: 1}}
	ended.StartsAt, ended.EndsAt = now.Add(-2*time.Hour), now.Add(-time.Hour)
	later.StartsAt, later.EndsAt = sale.EndsAt, sale.EndsAt.Add(time.Hour)
	requireStatus(t, http.StatusBadRequest, s.rival, http.MethodPost, "/api/flash-sales", free)
	requireStatus(t, http.StatusBadRequest, s.rival, http.MethodPost, "/api/flash-sales", ended)
	createdID(t, s.rival, "/api/flash-sales", sale)
	requireStatus(t, http.StatusConflict, s.rival, http.MethodPost, "/api/flash-sales", sale)
	next := createdID(t, s.rival, "/api/flash-sales", later)
	requireStatus(t, http.StatusConflict, s.rival, http.MethodPut, fmt.Sprintf("/api/flash-sales/%d", next), dto.UpdateFlashSaleRequest{Name: "Flash", StartsAt: now, EndsAt: later.EndsAt})
	requireStatus(t, http.StatusOK, s.rival, http.MethodPut, fmt.Sprintf("/api/flash-sales/%d", next), dto.UpdateFlashSaleRequest{Name: "Next", StartsAt: later.StartsAt, EndsAt: later.EndsAt.Add(time.Hour)})

	var product int64
	require.NoError(t, db.Raw("select product_id from product_variants where id = ?", s.mug).Scan(&product).Error)
	mug := getProduct(t, s.buyer, product).Variants[0]
	require.Equal(t, []int64{100, 1}, []int64{*mug.FlashSalePrice, mug.FlashAvailable})
	require.WithinDuration(t, sale.EndsAt, *mug.FlashEndsAt, time.Second)
	onSale := func() int {
		return len(getData[dto.ListProductsResponse](t, "", "/api/products?on_sale=true").Items)
	}
	require.Equal(t, 1, onSale(), "only the product in the sale")

	createdID(t, s.buyer, "/api/cart/items", dto.AddCartItemRequest{VariantID: s.mug, Quantity: 1})
	placeOrder(t, s.buyer, dto.CreateOrderRequest{AddressID: s.address})
	mug = getProduct(t, s.buyer, product).Variants[0]
	require.Nil(t, mug.FlashSalePrice, "a sold out sale has no price any more")
	require.Zero(t, onSale())
}
