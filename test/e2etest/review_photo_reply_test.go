package e2etest

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"testing"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/stretchr/testify/require"
)

// fileOf loads a public file and returns the status and the data.
func fileOf(t *testing.T, link string) (int, []byte) {
	t.Helper()
	res, err := http.Get(link)
	require.NoError(t, err)
	defer func() { require.NoError(t, res.Body.Close()) }()
	data, err := io.ReadAll(res.Body)
	require.NoError(t, err)
	if res.StatusCode == http.StatusOK {
		require.Equal(t, "image/png", res.Header.Get("Content-Type"), "the browser must show the photo")
	}
	return res.StatusCode, data
}

// TestReviewPhotosAndReply covers the photos of the buyer and the answer of the seller.
func TestReviewPhotosAndReply(t *testing.T) {
	s := seedTwoShops(t)
	var productID int64
	require.NoError(t, db.Raw("select id from products where slug = 'quokka-lamp'").Scan(&productID).Error)
	reviews := fmt.Sprintf("/api/products/%d/reviews", productID)
	mine := func(token string) dto.MyReviewResponse {
		return getData[dto.MyReviewResponse](t, token, reviews+"/_mine")
	}
	lamp, _ := s.ship(t, "")
	require.False(t, mine(s.buyer).CanReview, "the order is not completed")
	requireStatus(t, http.StatusOK, s.buyer, http.MethodPost, fmt.Sprintf("/api/orders/%d/complete", lamp.ID), nil)
	require.True(t, mine(s.buyer).CanReview)
	require.False(t, mine(s.rival).CanReview)
	requireStatus(t, http.StatusUnauthorized, "", http.MethodGet, reviews+"/_mine", nil)
	id := createdID(t, s.buyer, reviews, dto.CreateProductReviewRequest{Rating: 2, ReviewText: "broken"})
	review := fmt.Sprintf("%s/%d", reviews, id)
	list := func() dto.ProductReviewResponse {
		items := getData[dto.ListProductReviewsResponse](t, "", reviews).Items
		require.Len(t, items, 1)
		return items[0]
	}
	requireStatus(t, http.StatusOK, s.buyer, http.MethodPut, review, dto.UpdateProductReviewRequest{Rating: 2, ReviewText: "broken"})
	received := newsOf(t, s.owner, entity.NotificationTypeReviewReceived)
	require.Len(t, received, 1, "a changed review is no news")
	require.Equal(t, "A buyer gave Quokka Lamp 2 of 5 stars.", received[0].Message)
	require.Equal(t, productID, received[0].ProductID)
	require.Empty(t, newsOf(t, s.rival, entity.NotificationTypeReviewReceived))
	require.Empty(t, list().Photos)
	require.NotEmpty(t, list().Author.Name)

	photo := []byte("\x89PNG\r\n\x1a\n broken lamp")
	status, _ := uploadPhoto(t, s.owner, review+"/photos", photo)
	require.Equal(t, http.StatusNotFound, status, "only the author adds photos")
	status, _ = uploadPhoto(t, s.buyer, review+"/photos", []byte("<svg onload=alert(1)>"))
	require.Equal(t, http.StatusBadRequest, status)
	for range dto.MaxReviewPhotos {
		status, body := uploadPhoto(t, s.buyer, review+"/photos", photo)
		require.Equal(t, http.StatusOK, status, string(body))
	}
	status, _ = uploadPhoto(t, s.buyer, review+"/photos", photo)
	require.Equal(t, http.StatusConflict, status)
	require.Equal(t, list(), *mine(s.buyer).Review)
	require.False(t, mine(s.buyer).CanReview)
	require.Nil(t, mine(s.rival).Review)
	photos := list().Photos
	require.Len(t, photos, dto.MaxReviewPhotos)
	status, data := fileOf(t, photos[0].URL)
	require.Equal(t, http.StatusOK, status)
	require.Equal(t, photo, data)
	requireStatus(t, http.StatusOK, s.buyer, http.MethodDelete, fmt.Sprintf("%s/photos/%d", review, photos[0].ID), nil)
	require.Len(t, list().Photos, dto.MaxReviewPhotos-1)
	status, _ = fileOf(t, photos[0].URL)
	require.NotEqual(t, http.StatusOK, status)

	unanswered := func(token string) []dto.ProductReviewResponse {
		return getData[dto.ListProductReviewsResponse](t, token, "/api/products/_reviews?unanswered=true").Items
	}
	require.Len(t, unanswered(s.owner), 1)
	require.Equal(t, "Quokka Lamp", unanswered(s.owner)[0].ProductName)
	require.Empty(t, unanswered(s.rival))
	reply := dto.ReplyToReviewRequest{Text: "We send a new lamp."}
	for _, token := range []string{s.buyer, s.rival, adminToken(t)} {
		requireStatus(t, http.StatusForbidden, token, http.MethodPut, review+"/reply", reply)
	}
	before := list()
	requireStatus(t, http.StatusOK, s.owner, http.MethodPut, review+"/reply", reply)
	require.Equal(t, reply.Text, list().SellerReply)
	require.Equal(t, before.UpdatedAt, list().UpdatedAt, "a reply does not change the review")
	reply.Text = "We send a new lamp today."
	requireStatus(t, http.StatusOK, s.owner, http.MethodPut, review+"/reply", reply)
	news := newsOf(t, s.buyer, entity.NotificationTypeReviewReplied)
	require.Len(t, news, 1, "only the first reply is news")
	require.Equal(t, productID, news[0].ProductID)
	require.Zero(t, news[0].OrderID)
	require.Equal(t, "The seller of Quokka Lamp answered your review.", news[0].Message)
	require.Empty(t, unanswered(s.owner))
	require.Len(t, getData[dto.ListProductReviewsResponse](t, s.owner, "/api/products/_reviews").Items, 1)

	for query, want := range map[string]int{"rating=2": 1, "rating=5": 0, "with_photos=true": 1, "rating=2&with_photos=true": 1, "rating=5&with_photos=true": 0} {
		require.Len(t, getData[dto.ListProductReviewsResponse](t, "", reviews+"?"+query).Items, want, query)
	}
	requireStatus(t, http.StatusBadRequest, "", http.MethodGet, reviews+"?rating=6", nil)
	summary := getData[dto.ProductReviewSummaryResponse](t, "", reviews+"/summary")
	require.Equal(t, map[int]int64{1: 0, 2: 1, 3: 0, 4: 0, 5: 0}, summary.RatingCounts)
	require.Equal(t, int64(1), summary.PhotoReviewCount)

	// An update keeps the photos and the reply.
	requireStatus(t, http.StatusOK, s.buyer, http.MethodPut, review, dto.UpdateProductReviewRequest{Rating: 5, ReviewText: "fixed"})
	require.Len(t, list().Photos, dto.MaxReviewPhotos-1)
	require.Equal(t, reply.Text, list().SellerReply)

	// The seller has a second product with a review, and reads one review per page.
	lights := createdID(t, s.owner, "/api/products", dto.CreateProductRequest{Name: "Light", Slug: "light", CategoryID: categoryOf(t, productID), Status: "active"})
	createdID(t, s.buyer, "/api/cart/items", dto.AddCartItemRequest{VariantID: addVariant(t, s.owner, lights, "LIGHT", 1000, 5), Quantity: 1})
	light := placeOrder(t, s.buyer, dto.CreateOrderRequest{AddressID: s.address}).Orders[0]
	s.pay(t, light.ID)
	requireStatus(t, http.StatusOK, s.owner, http.MethodPost, fmt.Sprintf("/api/orders/%d/shipments", light.ID), dto.CreateShipmentRequest{Courier: "JNE", TrackingNumber: "T2"})
	requireStatus(t, http.StatusOK, s.buyer, http.MethodPost, fmt.Sprintf("/api/orders/%d/complete", light.ID), nil)
	second := createdID(t, s.buyer, fmt.Sprintf("/api/products/%d/reviews", lights), dto.CreateProductReviewRequest{Rating: 4})
	page := getData[dto.ListProductReviewsResponse](t, s.owner, "/api/products/_reviews?limit=1")
	require.Equal(t, second, page.Items[0].ID, "newest first")
	require.True(t, page.HasMore)
	page = getData[dto.ListProductReviewsResponse](t, s.owner, "/api/products/_reviews?limit=1&cursor="+url.QueryEscape(page.NextCursor))
	require.Equal(t, id, page.Items[0].ID)
	require.False(t, page.HasMore)

	// An admin removes the review with its photos.
	requireStatus(t, http.StatusNotFound, s.rival, http.MethodDelete, review, nil)
	requireStatus(t, http.StatusOK, adminToken(t), http.MethodDelete, review, nil)
	require.Empty(t, getData[dto.ListProductReviewsResponse](t, "", reviews).Items)
	var left int64
	require.NoError(t, db.Model(&entity.ProductReviewPhoto{}).Count(&left).Error)
	require.Zero(t, left)
	status, _ = fileOf(t, photos[1].URL)
	require.NotEqual(t, http.StatusOK, status)
}

// newsOf returns the notifications of one type.
func newsOf(t *testing.T, token string, notificationType string) []dto.NotificationResponse {
	t.Helper()
	news := []dto.NotificationResponse{}
	for _, item := range listNotifications(t, token).Items {
		if item.Type == notificationType {
			news = append(news, item)
		}
	}
	return news
}
