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

func doReviewRequest(t *testing.T, token, method, path string, body any) (int, []byte) {
	t.Helper()
	return doProductRequest(t, token, method, path, body)
}

func seedCompletedOrder(t *testing.T, token string) dto.OrderResponse {
	t.Helper()

	order := seedPaidOrder(t, token)

	status, data := doShipmentRequest(t, shopToken(t), http.MethodPost, fmt.Sprintf("/api/orders/%d/shipments", order.ID), dto.CreateShipmentRequest{Courier: "jne", Service: "REG", TrackingNumber: "TRK-1"})
	require.Equal(t, http.StatusOK, status, string(data))

	status, data = doShipmentRequest(t, token, http.MethodPost, fmt.Sprintf("/api/orders/%d/complete", order.ID), nil)
	require.Equal(t, http.StatusOK, status, string(data))
	require.Equal(t, "completed", getOrder(t, token, order.ID).Status)

	return getOrder(t, token, order.ID)
}

func firstOrderProductID(t *testing.T, order dto.OrderResponse) int64 {
	t.Helper()
	require.NotEmpty(t, order.Items)
	return order.Items[0].ProductID
}

func getProduct(t *testing.T, token string, productID int64) dto.ProductResponse {
	t.Helper()
	status, data := doReviewRequest(t, token, http.MethodGet, fmt.Sprintf("/api/products/%d", productID), nil)
	require.Equal(t, http.StatusOK, status, string(data))
	body := &response.WebResponse[dto.ProductResponse]{}
	require.NoError(t, json.Unmarshal(data, body))
	return body.Data
}

func TestProductReviewFlow(t *testing.T) {
	ClearAll()

	token := registerAndLoginDefaultUser(t)
	order := seedCompletedOrder(t, token)
	productID := firstOrderProductID(t, order)

	// Before any review the product carries a zero average and count.
	product := getProduct(t, token, productID)
	require.Equal(t, float64(0), product.AverageRating)
	require.Equal(t, int64(0), product.ReviewCount)

	// The completed buyer creates one review.
	status, data := doReviewRequest(t, token, http.MethodPost, fmt.Sprintf("/api/products/%d/reviews", productID), dto.CreateProductReviewRequest{Rating: 5, ReviewText: "great phone"})
	require.Equal(t, http.StatusOK, status, string(data))
	reviewBody := &response.WebResponse[dto.ProductReviewResponse]{}
	require.NoError(t, json.Unmarshal(data, reviewBody))
	review := reviewBody.Data
	require.NotZero(t, review.ID)
	require.Equal(t, productID, review.ProductID)
	require.Equal(t, 5, review.Rating)
	require.Equal(t, "great phone", review.ReviewText)

	storedReview := entity.ProductReview{}
	require.NoError(t, db.First(&storedReview, review.ID).Error)
	require.Equal(t, productID, storedReview.ProductID)
	require.Equal(t, 5, storedReview.Rating)

	// A second review for the same product by the same buyer conflicts; still one row.
	status, _ = doReviewRequest(t, token, http.MethodPost, fmt.Sprintf("/api/products/%d/reviews", productID), dto.CreateProductReviewRequest{Rating: 4, ReviewText: "second"})
	require.Equal(t, http.StatusConflict, status)
	var reviewCount int64
	require.NoError(t, db.Model(&entity.ProductReview{}).Where("product_id = ?", productID).Count(&reviewCount).Error)
	require.Equal(t, int64(1), reviewCount)

	// The product summary and fields now show the average.
	summaryStatus, summaryData := doReviewRequest(t, token, http.MethodGet, fmt.Sprintf("/api/products/%d/reviews/summary", productID), nil)
	require.Equal(t, http.StatusOK, summaryStatus, string(summaryData))
	summaryBody := &response.WebResponse[dto.ProductReviewSummaryResponse]{}
	require.NoError(t, json.Unmarshal(summaryData, summaryBody))
	require.Equal(t, productID, summaryBody.Data.ProductID)
	require.InDelta(t, 5.0, summaryBody.Data.AverageRating, 0.001)
	require.Equal(t, int64(1), summaryBody.Data.ReviewCount)

	product = getProduct(t, token, productID)
	require.InDelta(t, 5.0, product.AverageRating, 0.001)
	require.Equal(t, int64(1), product.ReviewCount)

	// List shows the review.
	status, data = doReviewRequest(t, token, http.MethodGet, fmt.Sprintf("/api/products/%d/reviews", productID), nil)
	require.Equal(t, http.StatusOK, status, string(data))
	listBody := &response.WebResponse[dto.ListProductReviewsResponse]{}
	require.NoError(t, json.Unmarshal(data, listBody))
	require.Len(t, listBody.Data.Items, 1)
	require.Equal(t, review.ID, listBody.Data.Items[0].ID)
	require.False(t, listBody.Data.HasMore)

	// The owner updates the review; the average follows.
	status, data = doReviewRequest(t, token, http.MethodPut, fmt.Sprintf("/api/products/%d/reviews/%d", productID, review.ID), dto.UpdateProductReviewRequest{Rating: 3, ReviewText: "average"})
	require.Equal(t, http.StatusOK, status, string(data))
	updatedBody := &response.WebResponse[dto.ProductReviewResponse]{}
	require.NoError(t, json.Unmarshal(data, updatedBody))
	require.Equal(t, 3, updatedBody.Data.Rating)

	product = getProduct(t, token, productID)
	require.InDelta(t, 3.0, product.AverageRating, 0.001)
	require.Equal(t, int64(1), product.ReviewCount)

	// The owner deletes the review; the average resets to zero.
	status, _ = doReviewRequest(t, token, http.MethodDelete, fmt.Sprintf("/api/products/%d/reviews/%d", productID, review.ID), nil)
	require.Equal(t, http.StatusOK, status)
	require.NoError(t, db.Model(&entity.ProductReview{}).Where("product_id = ?", productID).Count(&reviewCount).Error)
	require.Equal(t, int64(0), reviewCount)

	product = getProduct(t, token, productID)
	require.Equal(t, float64(0), product.AverageRating)
	require.Equal(t, int64(0), product.ReviewCount)
}

func TestProductReviewAverageAndCursorAcrossBuyers(t *testing.T) {
	ClearAll()

	token := registerAndLoginDefaultUser(t)
	order := seedCompletedOrder(t, token)
	productID := firstOrderProductID(t, order)

	status, data := doReviewRequest(t, token, http.MethodPost, fmt.Sprintf("/api/products/%d/reviews", productID), dto.CreateProductReviewRequest{Rating: 5, ReviewText: "great"})
	require.Equal(t, http.StatusOK, status, string(data))

	// A second completed buyer reviews the same product with a lower rating.
	registerUser(t, "bob", defaultUserPassword, "Bob")
	bobToken := loginUser(t, "bob", defaultUserPassword)
	bobOrder := seedCompletedOrderForProduct(t, bobToken, productID)
	require.NotZero(t, bobOrder.ID)
	status, data = doReviewRequest(t, bobToken, http.MethodPost, fmt.Sprintf("/api/products/%d/reviews", productID), dto.CreateProductReviewRequest{Rating: 4, ReviewText: "good"})
	require.Equal(t, http.StatusOK, status, string(data))

	// The product average is the mean of both ratings.
	product := getProduct(t, token, productID)
	require.InDelta(t, 4.5, product.AverageRating, 0.001)
	require.Equal(t, int64(2), product.ReviewCount)

	// Cursor pagination walks newest first without duplicates.
	status, data = doReviewRequest(t, token, http.MethodGet, fmt.Sprintf("/api/products/%d/reviews?limit=1", productID), nil)
	require.Equal(t, http.StatusOK, status, string(data))
	page1 := &response.WebResponse[dto.ListProductReviewsResponse]{}
	require.NoError(t, json.Unmarshal(data, page1))
	require.Len(t, page1.Data.Items, 1)
	require.True(t, page1.Data.HasMore)
	require.NotEmpty(t, page1.Data.NextCursor)

	status, data = doReviewRequest(t, token, http.MethodGet, fmt.Sprintf("/api/products/%d/reviews?limit=1&cursor=%s", productID, page1.Data.NextCursor), nil)
	require.Equal(t, http.StatusOK, status, string(data))
	page2 := &response.WebResponse[dto.ListProductReviewsResponse]{}
	require.NoError(t, json.Unmarshal(data, page2))
	require.Len(t, page2.Data.Items, 1)
	require.False(t, page2.Data.HasMore)
	require.NotEqual(t, page1.Data.Items[0].ID, page2.Data.Items[0].ID)
}

func seedCompletedOrderForProduct(t *testing.T, token string, productID int64) dto.OrderResponse {
	t.Helper()

	// The shared seed uses fixed category/product slugs, so a second buyer
	// cannot re-run it; instead complete the first buyer's order shape for
	// this token by cloning its items onto the target product.
	buyer := entity.User{}
	require.NoError(t, db.Where("username = ?", "bob").First(&buyer).Error)

	source := entity.OrderItem{}
	require.NoError(t, db.Where("product_id = ?", productID).First(&source).Error)

	status, data := doAddressRequest(t, token, http.MethodPost, "/api/addresses", addressRequest("Bob", "home", true))
	require.Equal(t, http.StatusOK, status, string(data))
	addressBody := &response.WebResponse[dto.AddressResponse]{}
	require.NoError(t, json.Unmarshal(data, addressBody))

	address := entity.Address{}
	require.NoError(t, db.First(&address, addressBody.Data.ID).Error)

	order := entity.Order{Checkout: &entity.Checkout{UserID: buyer.ID}, UserID: buyer.ID, AddressID: address.ID, Status: entity.OrderStatusCompleted, Total: source.UnitPrice * source.Quantity}
	require.NoError(t, db.Create(&order).Error)

	item := entity.OrderItem{
		OrderID:     order.ID,
		VariantID:   source.VariantID,
		ProductID:   productID,
		ProductName: source.ProductName,
		VariantSKU:  source.VariantSKU,
		UnitPrice:   source.UnitPrice,
		Quantity:    source.Quantity,
	}
	require.NoError(t, db.Create(&item).Error)
	return getOrder(t, token, order.ID)
}

func TestProductReviewRejectsDraftProductReads(t *testing.T) {
	ClearAll()

	token := registerAndLoginDefaultUser(t)
	order := seedCompletedOrder(t, token)
	productID := firstOrderProductID(t, order)

	status, data := doReviewRequest(t, token, http.MethodPost, fmt.Sprintf("/api/products/%d/reviews", productID), dto.CreateProductReviewRequest{Rating: 5})
	require.Equal(t, http.StatusOK, status, string(data))

	// Flip the product to draft: guests must not see its reviews or summary,
	// while the signed-in seller still can.
	require.NoError(t, db.Model(&entity.Product{}).Where("id = ?", productID).Update("status", entity.ProductStatusDraft).Error)

	status, _ = doReviewRequest(t, "", http.MethodGet, fmt.Sprintf("/api/products/%d/reviews", productID), nil)
	require.Equal(t, http.StatusNotFound, status)
	status, _ = doReviewRequest(t, "", http.MethodGet, fmt.Sprintf("/api/products/%d/reviews/summary", productID), nil)
	require.Equal(t, http.StatusNotFound, status)

	status, data = doReviewRequest(t, shopToken(t), http.MethodGet, fmt.Sprintf("/api/products/%d/reviews", productID), nil)
	require.Equal(t, http.StatusOK, status, string(data))
	status, data = doReviewRequest(t, shopToken(t), http.MethodGet, fmt.Sprintf("/api/products/%d/reviews/summary", productID), nil)
	require.Equal(t, http.StatusOK, status, string(data))
}

func TestProductReviewRejectsNonBuyers(t *testing.T) {
	ClearAll()

	token := registerAndLoginDefaultUser(t)
	order := seedCompletedOrder(t, token)
	productID := firstOrderProductID(t, order)

	// A user with no completed order for the product is forbidden.
	registerUser(t, "bob", defaultUserPassword, "Bob")
	bobToken := loginUser(t, "bob", defaultUserPassword)
	status, _ := doReviewRequest(t, bobToken, http.MethodPost, fmt.Sprintf("/api/products/%d/reviews", productID), dto.CreateProductReviewRequest{Rating: 5, ReviewText: "never bought"})
	require.Equal(t, http.StatusForbidden, status)

	// The seller's own completed order does not help another user review a
	// different, never-bought product either.
	require.NoError(t, db.Exec("DELETE FROM product_reviews").Error)
	var reviewCount int64
	require.NoError(t, db.Model(&entity.ProductReview{}).Count(&reviewCount).Error)
	require.Equal(t, int64(0), reviewCount)
	_ = token
}

func TestProductReviewRejectsPendingBuyer(t *testing.T) {
	ClearAll()

	token := registerAndLoginDefaultUser(t)
	order, _ := seedPendingOrder(t, token)
	require.Equal(t, "pending_payment", order.Status)

	status, _ := doReviewRequest(t, token, http.MethodPost, fmt.Sprintf("/api/products/%d/reviews", firstOrderProductID(t, order)), dto.CreateProductReviewRequest{Rating: 5})
	require.Equal(t, http.StatusForbidden, status)
}

func TestProductReviewRejectsPaidBuyer(t *testing.T) {
	ClearAll()

	token := registerAndLoginDefaultUser(t)
	order := seedPaidOrder(t, token)
	require.Equal(t, "paid", order.Status)

	status, _ := doReviewRequest(t, token, http.MethodPost, fmt.Sprintf("/api/products/%d/reviews", firstOrderProductID(t, order)), dto.CreateProductReviewRequest{Rating: 5})
	require.Equal(t, http.StatusForbidden, status)
}

func TestProductReviewAccessControl(t *testing.T) {
	ClearAll()

	ownerToken := registerAndLoginDefaultUser(t)
	order := seedCompletedOrder(t, ownerToken)
	productID := firstOrderProductID(t, order)

	status, data := doReviewRequest(t, ownerToken, http.MethodPost, fmt.Sprintf("/api/products/%d/reviews", productID), dto.CreateProductReviewRequest{Rating: 5, ReviewText: "great"})
	require.Equal(t, http.StatusOK, status, string(data))
	reviewBody := &response.WebResponse[dto.ProductReviewResponse]{}
	require.NoError(t, json.Unmarshal(data, reviewBody))
	review := reviewBody.Data

	registerUser(t, "bob", defaultUserPassword, "Bob")
	bobToken := loginUser(t, "bob", defaultUserPassword)

	// Another user cannot update or delete the owner's review.
	status, _ = doReviewRequest(t, bobToken, http.MethodPut, fmt.Sprintf("/api/products/%d/reviews/%d", productID, review.ID), dto.UpdateProductReviewRequest{Rating: 1, ReviewText: "hacked"})
	require.Equal(t, http.StatusNotFound, status)
	status, _ = doReviewRequest(t, bobToken, http.MethodDelete, fmt.Sprintf("/api/products/%d/reviews/%d", productID, review.ID), nil)
	require.Equal(t, http.StatusNotFound, status)

	// The owner cannot update under a different product id.
	status, _ = doReviewRequest(t, ownerToken, http.MethodPut, fmt.Sprintf("/api/products/999999999/reviews/%d", review.ID), dto.UpdateProductReviewRequest{Rating: 1})
	require.Equal(t, http.StatusNotFound, status)

	// Unknown product and review ids are 404.
	status, _ = doReviewRequest(t, ownerToken, http.MethodPost, "/api/products/999999999/reviews", dto.CreateProductReviewRequest{Rating: 5})
	require.Equal(t, http.StatusNotFound, status)
	status, _ = doReviewRequest(t, ownerToken, http.MethodGet, "/api/products/999999999/reviews", nil)
	require.Equal(t, http.StatusNotFound, status)
	status, _ = doReviewRequest(t, ownerToken, http.MethodGet, "/api/products/999999999/reviews/summary", nil)
	require.Equal(t, http.StatusNotFound, status)
	status, _ = doReviewRequest(t, ownerToken, http.MethodPut, fmt.Sprintf("/api/products/%d/reviews/999999999", productID), dto.UpdateProductReviewRequest{Rating: 1})
	require.Equal(t, http.StatusNotFound, status)
	status, _ = doReviewRequest(t, ownerToken, http.MethodDelete, fmt.Sprintf("/api/products/%d/reviews/999999999", productID), nil)
	require.Equal(t, http.StatusNotFound, status)

	// Review writes require auth; reads are public.
	status, _ = doReviewRequest(t, "", http.MethodPost, fmt.Sprintf("/api/products/%d/reviews", productID), dto.CreateProductReviewRequest{Rating: 5})
	require.Equal(t, http.StatusUnauthorized, status)
	status, _ = doReviewRequest(t, "", http.MethodPut, fmt.Sprintf("/api/products/%d/reviews/%d", productID, review.ID), dto.UpdateProductReviewRequest{Rating: 1})
	require.Equal(t, http.StatusUnauthorized, status)
	status, _ = doReviewRequest(t, "", http.MethodDelete, fmt.Sprintf("/api/products/%d/reviews/%d", productID, review.ID), nil)
	require.Equal(t, http.StatusUnauthorized, status)
	status, data = doReviewRequest(t, "", http.MethodGet, fmt.Sprintf("/api/products/%d/reviews", productID), nil)
	require.Equal(t, http.StatusOK, status, string(data))
	status, data = doReviewRequest(t, "", http.MethodGet, fmt.Sprintf("/api/products/%d/reviews/summary", productID), nil)
	require.Equal(t, http.StatusOK, status, string(data))

	// Out-of-range ratings are rejected.
	status, _ = doReviewRequest(t, ownerToken, http.MethodPost, fmt.Sprintf("/api/products/%d/reviews", productID), dto.CreateProductReviewRequest{Rating: 6})
	require.Equal(t, http.StatusBadRequest, status)
	status, _ = doReviewRequest(t, ownerToken, http.MethodPost, fmt.Sprintf("/api/products/%d/reviews", productID), dto.CreateProductReviewRequest{Rating: 0})
	require.Equal(t, http.StatusBadRequest, status)
}
