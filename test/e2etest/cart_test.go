package e2etest

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/inbound/http/response"
	"github.com/stretchr/testify/require"
)

func doCartRequest(t *testing.T, token, method, path string, body any) (int, []byte) {
	t.Helper()
	return doProductRequest(t, token, method, path, body)
}

func getCart(t *testing.T, token string) dto.CartResponse {
	t.Helper()
	status, data := doCartRequest(t, token, http.MethodGet, "/api/cart", nil)
	require.Equal(t, http.StatusOK, status, string(data))
	body := &response.WebResponse[dto.CartResponse]{}
	require.NoError(t, json.Unmarshal(data, body))
	return body.Data
}

func TestCartFlow(t *testing.T) {
	ClearAll()

	token := registerAndLoginDefaultUser(t)

	// Empty cart before first add.
	cart := getCart(t, token)
	require.Empty(t, cart.Items)
	require.Equal(t, int64(0), cart.Total)

	status, data := doProductRequest(t, adminToken(t), http.MethodPost, "/api/categories", categoryRequest("Electronics", "electronics", nil))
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
		Options: []dto.VariantOption{{Name: "color", Value: "red"}},
	})
	require.Equal(t, http.StatusOK, status, string(data))
	variantBody := &response.WebResponse[dto.ProductVariantResponse]{}
	require.NoError(t, json.Unmarshal(data, variantBody))
	variantID := variantBody.Data.ID
	require.NotZero(t, variantID)

	status, data = doVariantRequest(t, shopToken(t), http.MethodPost, fmt.Sprintf("/api/products/%d/variants", productID), dto.CreateProductVariantRequest{
		SKU: "PHONE-BLUE-M", Price: 100000, Stock: 0,
		Options: []dto.VariantOption{{Name: "color", Value: "blue"}},
	})
	require.Equal(t, http.StatusOK, status, string(data))
	oosVariantBody := &response.WebResponse[dto.ProductVariantResponse]{}
	require.NoError(t, json.Unmarshal(data, oosVariantBody))

	// First add beyond stock is rejected.
	status, data = doCartRequest(t, token, http.MethodPost, "/api/cart/items", dto.AddCartItemRequest{VariantID: variantID, Quantity: 99})
	require.Equal(t, http.StatusConflict, status, string(data))

	// Add variant to cart.
	status, data = doCartRequest(t, token, http.MethodPost, "/api/cart/items", dto.AddCartItemRequest{VariantID: variantID, Quantity: 2})
	require.Equal(t, http.StatusOK, status, string(data))
	itemBody := &response.WebResponse[dto.CartItemResponse]{}
	require.NoError(t, json.Unmarshal(data, itemBody))
	itemID := itemBody.Data.ID
	require.NotZero(t, itemID)
	require.Equal(t, int64(2), itemBody.Data.Quantity)
	require.Equal(t, int64(150000), itemBody.Data.Price)
	require.Equal(t, int64(300000), itemBody.Data.Subtotal)
	require.Equal(t, "Phone X", itemBody.Data.ProductName)
	require.Equal(t, "https://example.com/phone.jpg", itemBody.Data.ImageURL)
	require.Equal(t, []dto.VariantOption{{Name: "color", Value: "red"}}, itemBody.Data.Options)

	// Add same variant again: quantity merges, still one row.
	status, data = doCartRequest(t, token, http.MethodPost, "/api/cart/items", dto.AddCartItemRequest{VariantID: variantID, Quantity: 1})
	require.Equal(t, http.StatusOK, status, string(data))
	require.NoError(t, json.Unmarshal(data, itemBody))
	require.Equal(t, itemID, itemBody.Data.ID)
	require.Equal(t, int64(3), itemBody.Data.Quantity)

	cart = getCart(t, token)
	require.Len(t, cart.Items, 1)
	require.Equal(t, int64(3), cart.Items[0].Quantity)
	require.Equal(t, int64(5), cart.Items[0].Stock)
	require.Equal(t, int64(450000), cart.Total)
	cartID := cart.ID
	require.NotZero(t, cartID)

	// Out-of-stock variant is rejected.
	status, data = doCartRequest(t, token, http.MethodPost, "/api/cart/items", dto.AddCartItemRequest{VariantID: oosVariantBody.Data.ID, Quantity: 1})
	require.Equal(t, http.StatusConflict, status, string(data))

	// Merged quantity beyond stock is rejected.
	status, data = doCartRequest(t, token, http.MethodPost, "/api/cart/items", dto.AddCartItemRequest{VariantID: variantID, Quantity: 3})
	require.Equal(t, http.StatusConflict, status, string(data))

	// Unknown variant is 404.
	status, data = doCartRequest(t, token, http.MethodPost, "/api/cart/items", dto.AddCartItemRequest{VariantID: 999999999, Quantity: 1})
	require.Equal(t, http.StatusNotFound, status, string(data))

	// Update quantity; total follows.
	status, data = doCartRequest(t, token, http.MethodPut, fmt.Sprintf("/api/cart/items/%d", itemID), dto.UpdateCartItemRequest{Quantity: 4})
	require.Equal(t, http.StatusOK, status, string(data))
	require.NoError(t, json.Unmarshal(data, itemBody))
	require.Equal(t, int64(4), itemBody.Data.Quantity)
	require.Equal(t, int64(600000), itemBody.Data.Subtotal)

	// Quantity beyond stock on update is rejected.
	status, data = doCartRequest(t, token, http.MethodPut, fmt.Sprintf("/api/cart/items/%d", itemID), dto.UpdateCartItemRequest{Quantity: 99})
	require.Equal(t, http.StatusConflict, status, string(data))

	cart = getCart(t, token)
	require.Equal(t, int64(600000), cart.Total)
	require.Equal(t, cartID, cart.ID)

	// Remove item; cart total returns to zero but cart row stays.
	status, data = doCartRequest(t, token, http.MethodDelete, fmt.Sprintf("/api/cart/items/%d", itemID), nil)
	require.Equal(t, http.StatusOK, status, string(data))

	cart = getCart(t, token)
	require.Empty(t, cart.Items)
	require.Equal(t, int64(0), cart.Total)
	require.Equal(t, cartID, cart.ID)

	// Re-add after remove creates a fresh row (no unique conflict).
	status, data = doCartRequest(t, token, http.MethodPost, "/api/cart/items", dto.AddCartItemRequest{VariantID: variantID, Quantity: 1})
	require.Equal(t, http.StatusOK, status, string(data))
	require.NoError(t, json.Unmarshal(data, itemBody))
	require.Equal(t, int64(1), itemBody.Data.Quantity)

	cart = getCart(t, token)
	require.Len(t, cart.Items, 1)
	require.Equal(t, int64(150000), cart.Total)
}

func TestCartRequiresAuthAndIsolation(t *testing.T) {
	ClearAll()

	tokenA := registerAndLoginDefaultUser(t)

	status, data := doProductRequest(t, adminToken(t), http.MethodPost, "/api/categories", categoryRequest("Electronics", "electronics", nil))
	require.Equal(t, http.StatusOK, status, string(data))
	categoryBody := &response.WebResponse[dto.CategoryResponse]{}
	require.NoError(t, json.Unmarshal(data, categoryBody))

	status, data = doProductRequest(t, shopToken(t), http.MethodPost, "/api/products", dto.CreateProductRequest{
		Name: "Phone X", Slug: "phone-x", Description: "A phone", CategoryID: categoryBody.Data.ID, Status: "active",
	})
	require.Equal(t, http.StatusOK, status, string(data))
	productBody := &response.WebResponse[dto.ProductResponse]{}
	require.NoError(t, json.Unmarshal(data, productBody))

	status, data = doVariantRequest(t, shopToken(t), http.MethodPost, fmt.Sprintf("/api/products/%d/variants", productBody.Data.ID), dto.CreateProductVariantRequest{
		SKU: "PHONE-RED-M", Price: 150000, Stock: 10,
	})
	require.Equal(t, http.StatusOK, status, string(data))
	variantBody := &response.WebResponse[dto.ProductVariantResponse]{}
	require.NoError(t, json.Unmarshal(data, variantBody))

	status, data = doCartRequest(t, tokenA, http.MethodPost, "/api/cart/items", dto.AddCartItemRequest{VariantID: variantBody.Data.ID, Quantity: 1})
	require.Equal(t, http.StatusOK, status, string(data))
	itemBody := &response.WebResponse[dto.CartItemResponse]{}
	require.NoError(t, json.Unmarshal(data, itemBody))
	itemID := itemBody.Data.ID
	require.NotZero(t, itemID)

	// No auth: 401.
	req, err := http.NewRequest(http.MethodGet, apiURL("/api/cart"), nil)
	require.NoError(t, err)
	req.Header.Set("Accept", "application/json")
	res, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer func() { _ = res.Body.Close() }()
	require.Equal(t, http.StatusUnauthorized, res.StatusCode)

	// Second user sees an empty cart and cannot touch Alice's item.
	registerUser(t, "bob_user", "password12345", "Bob User")
	tokenB := loginUser(t, "bob_user", "password12345")

	cartB := getCart(t, tokenB)
	require.Empty(t, cartB.Items)

	status, data = doCartRequest(t, tokenB, http.MethodPut, fmt.Sprintf("/api/cart/items/%d", itemID), dto.UpdateCartItemRequest{Quantity: 9})
	require.Equal(t, http.StatusNotFound, status, string(data))

	status, data = doCartRequest(t, tokenB, http.MethodDelete, fmt.Sprintf("/api/cart/items/%d", itemID), nil)
	require.Equal(t, http.StatusNotFound, status, string(data))

	// Alice's cart is untouched.
	cartA := getCart(t, tokenA)
	require.Len(t, cartA.Items, 1)
	require.Equal(t, itemID, cartA.Items[0].ID)
	require.Equal(t, int64(1), cartA.Items[0].Quantity)
}
