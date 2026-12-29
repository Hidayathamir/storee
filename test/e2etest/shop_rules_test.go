package e2etest

import (
	"bytes"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/url"
	"sync"
	"testing"
	"time"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/internal/inbound/http/response"
	"github.com/stretchr/testify/require"
)

// placeOrder checks the cart out.
func placeOrder(t *testing.T, token string, req dto.CreateOrderRequest) dto.CheckoutResponse {
	t.Helper()
	status, data := doOrderRequest(t, token, http.MethodPost, "/api/orders", req)
	require.Equal(t, http.StatusOK, status, string(data))
	res := response.WebResponse[dto.CheckoutResponse]{}
	require.NoError(t, json.Unmarshal(data, &res))
	require.NotEmpty(t, res.Data.Orders)
	return res.Data
}

// createdID sends a create request and returns the id of the new row.
func createdID(t *testing.T, token, path string, body any) int64 {
	t.Helper()
	status, data := doProductRequest(t, token, http.MethodPost, path, body)
	require.Equal(t, http.StatusOK, status, string(data))
	res := response.WebResponse[struct {
		ID int64 `json:"id"`
	}]{}
	require.NoError(t, json.Unmarshal(data, &res))
	require.NotZero(t, res.Data.ID)
	return res.Data.ID
}

// seedShop returns a buyer who also sells, an address and an active product.
func seedShop(t *testing.T) (token string, addressID, productID int64) {
	t.Helper()
	ClearAll()
	ClearVouchers()
	ClearFlashSales()
	token = registerAndLoginDefaultUser(t)
	addressID = createdID(t, token, "/api/addresses", addressRequest("Alice", "home", true))
	categoryID := createdID(t, adminToken(t), "/api/categories", categoryRequest("Rules", "rules", nil))
	productID = createdID(t, token, "/api/products", dto.CreateProductRequest{
		Name: "Quokka Lamp", Slug: "quokka-lamp", Description: "lamp", CategoryID: categoryID, Status: "active",
	})
	return token, addressID, productID
}

// seedBuyer registers a user who can buy from the shop of seedShop.
func seedBuyer(t *testing.T) (token string, addressID int64) {
	t.Helper()
	token = otherUser(t, "buyer")
	return token, createdID(t, token, "/api/addresses", addressRequest("Bob", "home", true))
}

// TestSellerCannotBuyFromThemselves tries the cart, and then a cart from before the
// rule: the product changes its owner while it is in the cart.
func TestSellerCannotBuyFromThemselves(t *testing.T) {
	owner, _, productID := seedShop(t)
	buyer, addressID := seedBuyer(t)
	variantID := addVariant(t, owner, productID, "LAMP", 100, 10)
	item := dto.AddCartItemRequest{VariantID: variantID, Quantity: 1}
	requireStatus(t, http.StatusConflict, owner, http.MethodPost, "/api/cart/items", item)
	require.Empty(t, getCart(t, owner).Items)

	createdID(t, buyer, "/api/cart/items", item)
	require.NoError(t, db.Exec("update products set seller_id = (select id from users where username = 'buyer') where id = ?", productID).Error)
	status, data := doOrderRequest(t, buyer, http.MethodPost, "/api/orders", dto.CreateOrderRequest{AddressID: addressID})
	require.Equal(t, http.StatusConflict, status, string(data))
	require.Contains(t, string(data), "you cannot buy your own product: Quokka Lamp")
	require.Equal(t, int64(10), stockOf(t, variantID))
}

func addVariant(t *testing.T, token string, productID int64, sku string, price, stock int64) int64 {
	t.Helper()
	return createdID(t, token, fmt.Sprintf("/api/products/%d/variants", productID), dto.CreateProductVariantRequest{SKU: sku, Price: price, Stock: stock})
}

func TestSellerEditKeepsSoldStock(t *testing.T) {
	token, _, productID := seedShop(t)
	buyer, addressID := seedBuyer(t)
	variantID := addVariant(t, token, productID, "LAMP", 100, 10)
	createdID(t, buyer, "/api/cart/items", dto.AddCartItemRequest{VariantID: variantID, Quantity: 3})
	createdID(t, buyer, "/api/orders", dto.CreateOrderRequest{AddressID: addressID})

	path := fmt.Sprintf("/api/variants/%d", variantID)
	edit := dto.UpdateProductVariantRequest{SKU: "LAMP", Price: 90, Stock: new(int64(10)), ExpectedStock: new(int64(10))}
	status, data := doVariantRequest(t, token, http.MethodPut, path, edit)
	require.Equal(t, http.StatusConflict, status, string(data))
	edit.Stock, edit.ExpectedStock = nil, nil
	status, data = doVariantRequest(t, token, http.MethodPut, path, edit)
	require.Equal(t, http.StatusOK, status, string(data))

	variant := entity.ProductVariant{}
	require.NoError(t, db.Take(&variant, variantID).Error)
	require.Equal(t, []int64{7, 90}, []int64{variant.Stock, variant.Price})
}

func TestFlashPriceAboveRegularPriceIsIgnored(t *testing.T) {
	token, _, productID := seedShop(t)
	buyer, addressID := seedBuyer(t)
	variantID := addVariant(t, token, productID, "LAMP", 100, 10)
	createdID(t, token, "/api/flash-sales", dto.CreateFlashSaleRequest{
		Name: "Sale", StartsAt: time.Now().Add(-time.Hour), EndsAt: time.Now().Add(time.Hour),
		Variants: []dto.FlashSaleVariantRequest{{VariantID: variantID, FlashPrice: 80, FlashStock: 5}},
	})
	createdID(t, buyer, "/api/cart/items", dto.AddCartItemRequest{VariantID: variantID, Quantity: 1})
	require.Equal(t, int64(80), getCart(t, buyer).Total)

	status, data := doVariantRequest(t, token, http.MethodPut, fmt.Sprintf("/api/variants/%d", variantID), dto.UpdateProductVariantRequest{SKU: "LAMP", Price: 50})
	require.Equal(t, http.StatusOK, status, string(data))
	require.Equal(t, int64(50), getCart(t, buyer).Total)
	orderID := placeOrder(t, buyer, dto.CreateOrderRequest{AddressID: addressID}).Orders[0].ID
	order := entity.Order{}
	require.NoError(t, db.Take(&order, orderID).Error)
	require.Equal(t, int64(12050), order.Total)
	require.Zero(t, flashUsedCount(t, variantID))
}

func TestSalePriceShowsInEveryProductList(t *testing.T) {
	token, _, productID := seedShop(t)
	buyer, _ := seedBuyer(t)
	addVariant(t, token, productID, "LAMP-FULL", 100, 10)
	onSale := addVariant(t, token, productID, "LAMP-SALE", 100, 10)
	createdID(t, token, "/api/flash-sales", dto.CreateFlashSaleRequest{
		Name: "Sale", StartsAt: time.Now().Add(-time.Hour), EndsAt: time.Now().Add(time.Hour),
		Variants: []dto.FlashSaleVariantRequest{{VariantID: onSale, FlashPrice: 80, FlashStock: 5}},
	})
	createdID(t, buyer, fmt.Sprintf("/api/products/%d/wishlist", productID), nil)

	requireSale := func(products []dto.ProductResponse) {
		t.Helper()
		require.Len(t, products, 1)
		require.Len(t, products[0].Variants, 2)
		for _, variant := range products[0].Variants {
			if variant.ID != onSale {
				require.Nil(t, variant.FlashSalePrice)
				continue
			}
			require.NotNil(t, variant.FlashSalePrice)
			require.Equal(t, int64(80), *variant.FlashSalePrice)
		}
	}
	requireSale(getData[dto.ListProductsResponse](t, buyer, "/api/products").Items)
	require.Eventually(t, func() bool {
		return len(getData[dto.SearchProductsResponse](t, buyer, "/api/products/_search").Items) == 1
	}, 30*time.Second, 500*time.Millisecond)
	requireSale(getData[dto.SearchProductsResponse](t, buyer, "/api/products/_search").Items)
	wishlist := getData[dto.ListWishlistResponse](t, buyer, "/api/wishlist").Items
	require.Len(t, wishlist, 1)
	requireSale([]dto.ProductResponse{*wishlist[0].Product})
}

func TestBuyerCanRemoveDeletedVariantAndCheckOut(t *testing.T) {
	token, _, productID := seedShop(t)
	buyer, addressID := seedBuyer(t)
	kept := addVariant(t, token, productID, "LAMP-KEPT", 100, 10)
	gone := addVariant(t, token, productID, "LAMP-GONE", 100, 10)
	for _, id := range []int64{kept, gone} {
		createdID(t, buyer, "/api/cart/items", dto.AddCartItemRequest{VariantID: id, Quantity: 1})
	}
	status, data := doVariantRequest(t, token, http.MethodDelete, fmt.Sprintf("/api/variants/%d", gone), nil)
	require.Equal(t, http.StatusOK, status, string(data))
	status, _ = doOrderRequest(t, buyer, http.MethodPost, "/api/orders", dto.CreateOrderRequest{AddressID: addressID})
	require.Equal(t, http.StatusConflict, status)

	cart := getCart(t, buyer)
	require.Len(t, cart.Items, 2)
	require.Equal(t, int64(100), cart.Total)
	for _, item := range cart.Items {
		require.Equal(t, item.VariantID == gone, item.Unavailable)
		if item.Unavailable {
			status, data = doCartRequest(t, buyer, http.MethodDelete, fmt.Sprintf("/api/cart/items/%d", item.ID), nil)
			require.Equal(t, http.StatusOK, status, string(data))
		}
	}
	createdID(t, buyer, "/api/orders", dto.CreateOrderRequest{AddressID: addressID})
}

// TestCrossedCheckoutsDoNotDeadlock uses variants 1..4 of products A, B, A and
// B: cart X holds 1 and 4, cart Y holds 2 and 3, so their product order differs.
func TestCrossedCheckoutsDoNotDeadlock(t *testing.T) {
	owner, _, productA := seedShop(t)
	tokenX, addressX := seedBuyer(t)
	categoryID := createdID(t, adminToken(t), "/api/categories", categoryRequest("Second", "second", nil))
	productB := createdID(t, owner, "/api/products", dto.CreateProductRequest{Name: "B", Slug: "b", Description: "b", CategoryID: categoryID, Status: "active"})
	variants := make([]int64, 0, 4)
	for i, productID := range []int64{productA, productB, productA, productB} {
		variants = append(variants, addVariant(t, owner, productID, fmt.Sprintf("SKU-%d", i), 100, 1000))
	}
	registerUser(t, "crossed", defaultUserPassword, "Crossed")
	tokenY := loginUser(t, "crossed", defaultUserPassword)
	addressY := createdID(t, tokenY, "/api/addresses", addressRequest("Bob", "home", true))

	for range 15 {
		for i, token := range []string{tokenX, tokenY, tokenY, tokenX} {
			createdID(t, token, "/api/cart/items", dto.AddCartItemRequest{VariantID: variants[i], Quantity: 1})
		}
		statuses := make([]int, 2)
		wg := sync.WaitGroup{}
		for i, buyer := range []struct {
			token   string
			address int64
		}{{tokenX, addressX}, {tokenY, addressY}} {
			wg.Go(func() {
				statuses[i], _, _ = rawCancelExpiryRequest(buyer.token, http.MethodPost, "/api/orders", dto.CreateOrderRequest{AddressID: buyer.address})
			})
		}
		wg.Wait()
		require.Equal(t, []int{http.StatusOK, http.StatusOK}, statuses)
	}
}

func TestSearchFollowsStock(t *testing.T) {
	token, _, productID := seedShop(t)
	buyer, addressID := seedBuyer(t)
	variantID := addVariant(t, token, productID, "LAMP", 100, 1)
	inStock := func() []int64 {
		WaitForAsyncEventsToDrain()
		return searchIDs(searchProducts(t, "", "?q=quokka&in_stock=true").Items)
	}
	require.Contains(t, inStock(), productID)

	createdID(t, buyer, "/api/cart/items", dto.AddCartItemRequest{VariantID: variantID, Quantity: 1})
	orderID := placeOrder(t, buyer, dto.CreateOrderRequest{AddressID: addressID}).Orders[0].ID
	require.NotContains(t, inStock(), productID, "a sold-out product must leave the in-stock filter")

	status, data := doOrderRequest(t, buyer, http.MethodPost, fmt.Sprintf("/api/orders/%d/cancel", orderID), nil)
	require.Equal(t, http.StatusOK, status, string(data))
	require.Contains(t, inStock(), productID, "a cancelled order must return the stock to search")

	status, _ = doSearchRequest(t, "", "/api/products/_search?q=quokka&offset=10000")
	require.Equal(t, http.StatusBadRequest, status)
}

func TestDeletedImageFileStaysWhileAnOrderShowsIt(t *testing.T) {
	token, _, productID := seedShop(t)
	buyer, addressID := seedBuyer(t)
	variantID := addVariant(t, token, productID, "LAMP", 100, 10)
	path := fmt.Sprintf("/api/products/%d/images", productID)
	upload := func() string {
		body := bytes.Buffer{}
		writer := multipart.NewWriter(&body)
		part, err := writer.CreateFormFile("file", "lamp.png")
		require.NoError(t, err)
		_, err = part.Write([]byte("\x89PNG\r\n\x1a\nfixture"))
		require.NoError(t, err)
		require.NoError(t, writer.Close())
		req, err := http.NewRequest(http.MethodPost, apiURL(path), &body)
		require.NoError(t, err)
		req.Header.Set("Content-Type", writer.FormDataContentType())
		req.Header.Set("Authorization", bearerToken(token))
		res, err := http.DefaultClient.Do(req)
		require.NoError(t, err)
		defer func() { _ = res.Body.Close() }()
		require.Equal(t, http.StatusOK, res.StatusCode)
		product := response.WebResponse[dto.ProductResponse]{}
		require.NoError(t, json.NewDecoder(res.Body).Decode(&product))
		return product.Data.Images[len(product.Data.Images)-1]
	}
	remove := func(image string) int {
		status, data := doProductRequest(t, token, http.MethodDelete, path+"?image_url="+url.QueryEscape(image), nil)
		require.Equal(t, http.StatusOK, status, string(data))
		res, err := http.Get(image)
		require.NoError(t, err)
		require.NoError(t, res.Body.Close())
		return res.StatusCode
	}

	ordered := upload()
	createdID(t, buyer, "/api/cart/items", dto.AddCartItemRequest{VariantID: variantID, Quantity: 1})
	createdID(t, buyer, "/api/orders", dto.CreateOrderRequest{AddressID: addressID})
	require.Equal(t, http.StatusOK, remove(ordered))
	require.Equal(t, http.StatusNotFound, remove(upload()))
}
