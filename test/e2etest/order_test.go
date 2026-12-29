package e2etest

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/internal/inbound/http/response"
	"github.com/stretchr/testify/require"
)

func doOrderRequest(t *testing.T, token, method, path string, body any) (int, []byte) {
	t.Helper()
	return doProductRequest(t, token, method, path, body)
}

func TestOrderFlow(t *testing.T) {
	ClearAll()

	token := registerAndLoginDefaultUser(t)

	status, data := doAddressRequest(t, token, http.MethodPost, "/api/addresses", addressRequest("Alice", "home", true))
	require.Equal(t, http.StatusOK, status, string(data))
	addressBody := &response.WebResponse[dto.AddressResponse]{}
	require.NoError(t, json.Unmarshal(data, addressBody))
	addressID := addressBody.Data.ID
	require.NotZero(t, addressID)

	// Empty cart cannot checkout.
	status, _ = doOrderRequest(t, token, http.MethodPost, "/api/orders", dto.CreateOrderRequest{AddressID: addressID})
	require.Equal(t, http.StatusBadRequest, status)

	status, data = doProductRequest(t, adminToken(t), http.MethodPost, "/api/categories", categoryRequest("Electronics", "electronics", nil))
	require.Equal(t, http.StatusOK, status, string(data))
	categoryBody := &response.WebResponse[dto.CategoryResponse]{}
	require.NoError(t, json.Unmarshal(data, categoryBody))
	categoryID := categoryBody.Data.ID
	require.NotZero(t, categoryID)

	status, data = doProductRequest(t, shopToken(t), http.MethodPost, "/api/products", dto.CreateProductRequest{
		Name: "Phone X", Slug: "phone-x", Description: "A phone", CategoryID: categoryID, Status: "active",
		Images: []string{"https://example.com/phone.jpg"},
	})
	require.Equal(t, http.StatusOK, status, string(data))
	productBody := &response.WebResponse[dto.ProductResponse]{}
	require.NoError(t, json.Unmarshal(data, productBody))
	productID := productBody.Data.ID
	require.NotZero(t, productID)

	status, data = doVariantRequest(t, shopToken(t), http.MethodPost, fmt.Sprintf("/api/products/%d/variants", productID), dto.CreateProductVariantRequest{
		SKU: "PHONE-RED-M", Price: 150000, Stock: 5,
		Options: []dto.VariantOption{{Name: "color", Value: "red"}, {Name: "size", Value: "M"}},
	})
	require.Equal(t, http.StatusOK, status, string(data))
	variantBody := &response.WebResponse[dto.ProductVariantResponse]{}
	require.NoError(t, json.Unmarshal(data, variantBody))
	variantID := variantBody.Data.ID
	require.NotZero(t, variantID)

	status, data = doProductRequest(t, shopToken(t), http.MethodPost, "/api/products", dto.CreateProductRequest{
		Name: "Phone Case", Slug: "phone-case", Description: "A case", CategoryID: categoryID, Status: "active",
	})
	require.Equal(t, http.StatusOK, status, string(data))
	caseProductBody := &response.WebResponse[dto.ProductResponse]{}
	require.NoError(t, json.Unmarshal(data, caseProductBody))
	caseProductID := caseProductBody.Data.ID
	require.NotZero(t, caseProductID)

	status, data = doVariantRequest(t, shopToken(t), http.MethodPost, fmt.Sprintf("/api/products/%d/variants", caseProductID), dto.CreateProductVariantRequest{
		SKU: "CASE-BLUE", Price: 50000, Stock: 3,
		Options: []dto.VariantOption{{Name: "color", Value: "blue"}},
	})
	require.Equal(t, http.StatusOK, status, string(data))
	caseVariantBody := &response.WebResponse[dto.ProductVariantResponse]{}
	require.NoError(t, json.Unmarshal(data, caseVariantBody))
	caseVariantID := caseVariantBody.Data.ID
	require.NotZero(t, caseVariantID)

	// Cart with two items.
	status, data = doCartRequest(t, token, http.MethodPost, "/api/cart/items", dto.AddCartItemRequest{VariantID: variantID, Quantity: 2})
	require.Equal(t, http.StatusOK, status, string(data))
	status, data = doCartRequest(t, token, http.MethodPost, "/api/cart/items", dto.AddCartItemRequest{VariantID: caseVariantID, Quantity: 1})
	require.Equal(t, http.StatusOK, status, string(data))

	// Unknown address cannot checkout.
	status, _ = doOrderRequest(t, token, http.MethodPost, "/api/orders", dto.CreateOrderRequest{AddressID: 999999999})
	require.Equal(t, http.StatusNotFound, status)

	// Create order from cart.
	status, data = doOrderRequest(t, token, http.MethodPost, "/api/orders", dto.CreateOrderRequest{AddressID: addressID})
	require.Equal(t, http.StatusOK, status, string(data))
	orderBody := &response.WebResponse[dto.CheckoutResponse]{}
	require.NoError(t, json.Unmarshal(data, orderBody))
	order := orderBody.Data.Orders[0]
	require.NotZero(t, order.ID)
	require.Equal(t, addressID, order.AddressID)
	require.Equal(t, "pending_payment", order.Status)
	require.Equal(t, int64(350000), order.Total)
	require.Len(t, order.Items, 2)
	require.Equal(t, "Phone X", order.Items[0].ProductName)
	require.Equal(t, "PHONE-RED-M", order.Items[0].VariantSKU)
	require.Equal(t, int64(150000), order.Items[0].UnitPrice)
	require.Equal(t, int64(2), order.Items[0].Quantity)
	require.Equal(t, []dto.VariantOption{{Name: "color", Value: "red"}, {Name: "size", Value: "M"}}, order.Items[0].Options)
	require.Equal(t, "Phone Case", order.Items[1].ProductName)
	require.Equal(t, int64(50000), order.Items[1].UnitPrice)

	// Cart is empty after checkout.
	cart := getCart(t, token)
	require.Empty(t, cart.Items)
	require.Equal(t, int64(0), cart.Total)

	// Second checkout on the now-empty cart fails.
	status, _ = doOrderRequest(t, token, http.MethodPost, "/api/orders", dto.CreateOrderRequest{AddressID: addressID})
	require.Equal(t, http.StatusBadRequest, status)

	// Stock decremented: phone 5-2=3, case 3-1=2 (read via cart add limits).
	status, data = doCartRequest(t, token, http.MethodPost, "/api/cart/items", dto.AddCartItemRequest{VariantID: variantID, Quantity: 4})
	require.Equal(t, http.StatusConflict, status, string(data))
	status, data = doCartRequest(t, token, http.MethodPost, "/api/cart/items", dto.AddCartItemRequest{VariantID: variantID, Quantity: 3})
	require.Equal(t, http.StatusOK, status, string(data))
	addedItem := &response.WebResponse[dto.CartItemResponse]{}
	require.NoError(t, json.Unmarshal(data, addedItem))
	require.Equal(t, int64(3), addedItem.Data.Stock)
	status, data = doCartRequest(t, token, http.MethodPost, "/api/cart/items", dto.AddCartItemRequest{VariantID: caseVariantID, Quantity: 3})
	require.Equal(t, http.StatusConflict, status, string(data))

	// Editing the product later does not change the order snapshot.
	status, data = doProductRequest(t, shopToken(t), http.MethodPut, fmt.Sprintf("/api/products/%d", productID), dto.UpdateProductRequest{
		Name: "Phone Y", Slug: "phone-x", Description: "A phone", CategoryID: categoryID, Status: "active",
	})
	require.Equal(t, http.StatusOK, status, string(data))
	status, data = doVariantRequest(t, shopToken(t), http.MethodPut, fmt.Sprintf("/api/variants/%d", variantID), dto.UpdateProductVariantRequest{
		SKU: "PHONE-RED-M", Price: 999999,
		Options: []dto.VariantOption{{Name: "color", Value: "green"}},
	})
	require.Equal(t, http.StatusOK, status, string(data))

	status, data = doOrderRequest(t, token, http.MethodGet, fmt.Sprintf("/api/orders/%d", order.ID), nil)
	require.Equal(t, http.StatusOK, status, string(data))
	fetched := &response.WebResponse[dto.OrderResponse]{}
	require.NoError(t, json.Unmarshal(data, fetched))
	require.Equal(t, int64(350000), fetched.Data.Total)
	require.Equal(t, "Phone X", fetched.Data.Items[0].ProductName)
	require.Equal(t, int64(150000), fetched.Data.Items[0].UnitPrice)
	require.Equal(t, []dto.VariantOption{{Name: "color", Value: "red"}, {Name: "size", Value: "M"}}, fetched.Data.Items[0].Options)

	// Order list shows the order; unknown order is 404.
	status, data = doOrderRequest(t, token, http.MethodGet, "/api/orders", nil)
	require.Equal(t, http.StatusOK, status, string(data))
	listed := &response.WebResponse[dto.ListOrdersResponse]{}
	require.NoError(t, json.Unmarshal(data, listed))
	require.Len(t, listed.Data.Items, 1)
	require.Equal(t, order.ID, listed.Data.Items[0].ID)

	status, _ = doOrderRequest(t, token, http.MethodGet, "/api/orders/999999999", nil)
	require.Equal(t, http.StatusNotFound, status)

	// Checkout fails when stock was lowered after the cart add.
	var left int64
	require.NoError(t, db.Model(&entity.ProductVariant{}).Where("id = ?", variantID).Select("stock").Scan(&left).Error)
	status, data = doVariantRequest(t, shopToken(t), http.MethodPut, fmt.Sprintf("/api/variants/%d", variantID), dto.UpdateProductVariantRequest{
		SKU: "PHONE-RED-M", Price: 999999, Stock: new(int64(1)), ExpectedStock: &left,
		Options: []dto.VariantOption{{Name: "color", Value: "green"}},
	})
	require.Equal(t, http.StatusOK, status, string(data))
	status, _ = doOrderRequest(t, token, http.MethodPost, "/api/orders", dto.CreateOrderRequest{AddressID: addressID})
	require.Equal(t, http.StatusConflict, status)

	// Another user cannot read or reuse this order or address.
	registerUser(t, "bob", defaultUserPassword, "Bob")
	otherToken := loginUser(t, "bob", defaultUserPassword)
	status, _ = doOrderRequest(t, otherToken, http.MethodGet, fmt.Sprintf("/api/orders/%d", order.ID), nil)
	require.Equal(t, http.StatusNotFound, status)
	status, data = doOrderRequest(t, otherToken, http.MethodGet, "/api/orders", nil)
	require.Equal(t, http.StatusOK, status, string(data))
	otherListed := &response.WebResponse[dto.ListOrdersResponse]{}
	require.NoError(t, json.Unmarshal(data, otherListed))
	require.Empty(t, otherListed.Data.Items)
	status, _ = doOrderRequest(t, otherToken, http.MethodPost, "/api/orders", dto.CreateOrderRequest{AddressID: addressID})
	require.Equal(t, http.StatusNotFound, status)
}
