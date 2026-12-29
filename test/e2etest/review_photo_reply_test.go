package e2etest

import (
	"fmt"
	"io"
	"net/http"
	"testing"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/stretchr/testify/require"
)

func fileOf(t *testing.T, url string) (int, []byte) {
	t.Helper()
	res, err := http.Get(url)
	require.NoError(t, err)
	defer func() { require.NoError(t, res.Body.Close()) }()
	data, err := io.ReadAll(res.Body)
	require.NoError(t, err)
	return res.StatusCode, data
}

// TestReviewPhotosAndReply covers the photos of the buyer and the answer of the seller.
func TestReviewPhotosAndReply(t *testing.T) {
	s := seedTwoShops(t)
	var productID int64
	require.NoError(t, db.Raw("select id from products where slug = 'quokka-lamp'").Scan(&productID).Error)
	lamp, _ := s.ship(t, "")
	requireStatus(t, http.StatusOK, s.buyer, http.MethodPost, fmt.Sprintf("/api/orders/%d/complete", lamp.ID), nil)
	reviews := fmt.Sprintf("/api/products/%d/reviews", productID)
	id := createdID(t, s.buyer, reviews, dto.CreateProductReviewRequest{Rating: 2, ReviewText: "broken"})
	review := fmt.Sprintf("%s/%d", reviews, id)
	list := func() dto.ProductReviewResponse {
		items := getData[dto.ListProductReviewsResponse](t, "", reviews).Items
		require.Len(t, items, 1)
		return items[0]
	}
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
	require.Empty(t, unanswered(s.owner))
	require.Len(t, getData[dto.ListProductReviewsResponse](t, s.owner, "/api/products/_reviews").Items, 1)

	// An update keeps the photos and the reply.
	requireStatus(t, http.StatusOK, s.buyer, http.MethodPut, review, dto.UpdateProductReviewRequest{Rating: 5, ReviewText: "fixed"})
	require.Len(t, list().Photos, dto.MaxReviewPhotos-1)
	require.Equal(t, reply.Text, list().SellerReply)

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
