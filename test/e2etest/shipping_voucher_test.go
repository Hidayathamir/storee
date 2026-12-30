package e2etest

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/inbound/http/response"
	"github.com/stretchr/testify/require"
)

func postData[T any](t *testing.T, token, path string, body any) T {
	t.Helper()
	status, data := doProductRequest(t, token, http.MethodPost, path, body)
	require.Equal(t, http.StatusOK, status, string(data))
	res := response.WebResponse[T]{}
	require.NoError(t, json.Unmarshal(data, &res))
	return res.Data
}

// TestShippingVoucher combines a free shipping voucher with a discount voucher at two shops.
func TestShippingVoucher(t *testing.T) {
	s := seedTwoShops(t)
	admin := adminToken(t)
	free := dto.CreateVoucherRequest{Code: "FREESHIP", DiscountType: "shipping", DiscountValue: 20000, MinSpend: 7000, UsageLimit: 1, ExpiresAt: time.Now().Add(time.Hour)}
	requireStatus(t, http.StatusForbidden, s.owner, http.MethodPost, "/api/vouchers", free)
	createdID(t, admin, "/api/vouchers", free)
	createdID(t, admin, "/api/vouchers", dto.CreateVoucherRequest{Code: "ALL700", DiscountType: "amount", DiscountValue: 700, ExpiresAt: time.Now().Add(time.Hour)})

	createdID(t, s.buyer, "/api/cart/items", dto.AddCartItemRequest{VariantID: s.lamp, Quantity: 2})
	order := dto.CreateOrderRequest{AddressID: s.address, ShippingVoucherCode: "FREESHIP"}
	requireStatus(t, http.StatusBadRequest, s.buyer, http.MethodPost, "/api/orders", order)
	createdID(t, s.buyer, "/api/cart/items", dto.AddCartItemRequest{VariantID: s.mug, Quantity: 1})
	requireStatus(t, http.StatusBadRequest, s.buyer, http.MethodPost, "/api/orders", dto.CreateOrderRequest{AddressID: s.address, VoucherCode: "FREESHIP"})
	requireStatus(t, http.StatusBadRequest, s.buyer, http.MethodPost, "/api/orders", dto.CreateOrderRequest{AddressID: s.address, ShippingVoucherCode: "ALL700"})

	order.VoucherCode = "ALL700"
	quote := postData[dto.CartPreviewResponse](t, s.buyer, "/api/cart/preview", dto.CartPreviewRequest{AddressID: s.address, VoucherCode: "ALL700", ShippingVoucherCode: "FREESHIP"})
	placed := placeOrder(t, s.buyer, order)
	require.Equal(t, int64(20000), placed.ShippingDiscount)
	require.Equal(t, int64(700), placed.DiscountAmount)
	require.Equal(t, placed.Subtotal-700+placed.ShippingCost-20000, placed.Total)
	require.Equal(t, []int64{placed.ShippingCost, placed.ShippingDiscount, placed.Total}, []int64{quote.ShippingCost, quote.ShippingDiscount, quote.Total}, "the buyer pays the price that the checkout showed")
	var given int64
	for _, one := range placed.Orders {
		require.Equal(t, one.Subtotal-one.DiscountAmount+one.ShippingCost-one.ShippingDiscount, one.Total)
		require.Equal(t, one.Subtotal, one.SellerAmount, "the platform pays for both vouchers")
		given += one.ShippingDiscount
	}
	require.Equal(t, int64(20000), given)

	used := func(code string) (n int64) {
		require.NoError(t, db.Raw("select used_count from vouchers where code = ?", code).Scan(&n).Error)
		return n
	}
	require.Equal(t, []int64{1, 1}, []int64{used("FREESHIP"), used("ALL700")})
	createdID(t, s.buyer, "/api/cart/items", dto.AddCartItemRequest{VariantID: s.mug, Quantity: 2})
	requireStatus(t, http.StatusConflict, s.buyer, http.MethodPost, "/api/orders", dto.CreateOrderRequest{AddressID: s.address, ShippingVoucherCode: "FREESHIP"})

	requireStatus(t, http.StatusOK, s.buyer, http.MethodPost, fmt.Sprintf("/api/orders/%d/cancel", placed.Orders[0].ID), nil)
	require.Equal(t, []int64{0, 0}, []int64{used("FREESHIP"), used("ALL700")}, "a cancelled order gives both uses back")
	again := placeOrder(t, s.buyer, dto.CreateOrderRequest{AddressID: s.address, ShippingVoucherCode: "FREESHIP"})
	require.Equal(t, min(int64(20000), again.ShippingCost), again.ShippingDiscount)
}

// TestCartVouchers lists only the vouchers that belong to the cart and that the buyer has not used up.
func TestCartVouchers(t *testing.T) {
	s := seedTwoShops(t)
	admin := adminToken(t)
	soon := time.Now().Add(time.Hour)
	createdID(t, admin, "/api/vouchers", dto.CreateVoucherRequest{Code: "ALL100", DiscountType: "amount", DiscountValue: 100, ExpiresAt: soon})
	createdID(t, admin, "/api/vouchers", dto.CreateVoucherRequest{Code: "RICH", DiscountType: "amount", DiscountValue: 900, MinSpend: 1000000, ExpiresAt: soon})
	createdID(t, s.owner, "/api/vouchers", dto.CreateVoucherRequest{Code: "LAMP50", DiscountType: "percent", DiscountValue: 50, ExpiresAt: soon})
	createdID(t, s.rival, "/api/vouchers", dto.CreateVoucherRequest{Code: "MUGS", DiscountType: "amount", DiscountValue: 10, ExpiresAt: soon})
	list := func() (codes []string) {
		status, data := doProductRequest(t, s.buyer, http.MethodGet, "/api/cart/vouchers", nil)
		require.Equal(t, http.StatusOK, status, string(data))
		res := response.WebResponse[dto.ListCartVouchersResponse]{}
		require.NoError(t, json.Unmarshal(data, &res))
		for _, item := range res.Data.Items {
			codes = append(codes, fmt.Sprintf("%s %d %s", item.Code, item.Saving, item.Reason))
		}
		return codes
	}
	require.Empty(t, list(), "an empty cart has no vouchers")

	createdID(t, s.buyer, "/api/cart/items", dto.AddCartItemRequest{VariantID: s.lamp, Quantity: 2})
	require.Equal(t, []string{"LAMP50 1000 ", "ALL100 100 ", "RICH 0 voucher minimum spend not met"}, list())

	placeOrder(t, s.buyer, dto.CreateOrderRequest{AddressID: s.address, VoucherCode: "LAMP50"})
	createdID(t, s.buyer, "/api/cart/items", dto.AddCartItemRequest{VariantID: s.lamp, Quantity: 1})
	require.Equal(t, []string{"ALL100 100 ", "RICH 0 voucher minimum spend not met"}, list(), "a used voucher is gone")
}
