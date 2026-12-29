package e2etest

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/internal/inbound/http/response"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func doWishlistRequest(t *testing.T, token, method, path string, body any) (int, []byte) {
	t.Helper()
	return doProductRequest(t, token, method, path, body)
}

func seedWishlistProduct(t *testing.T, token string) int64 {
	t.Helper()

	status, data := doProductRequest(t, adminToken(t), http.MethodPost, "/api/categories", categoryRequest("Electronics", "electronics", nil))
	require.Equal(t, http.StatusOK, status, string(data))
	categoryBody := &response.WebResponse[dto.CategoryResponse]{}
	require.NoError(t, json.Unmarshal(data, categoryBody))

	status, data = doProductRequest(t, token, http.MethodPost, "/api/products", dto.CreateProductRequest{
		Name: "Phone X", Slug: "phone-x", Description: "A phone", CategoryID: categoryBody.Data.ID, Status: "active",
	})
	require.Equal(t, http.StatusOK, status, string(data))
	productBody := &response.WebResponse[dto.ProductResponse]{}
	require.NoError(t, json.Unmarshal(data, productBody))
	return productBody.Data.ID
}

func TestWishlistFlow(t *testing.T) {
	ClearAll()

	token := registerAndLoginDefaultUser(t)
	productID := seedWishlistProduct(t, token)

	// Status starts false for a known product.
	status, data := doWishlistRequest(t, token, http.MethodGet, fmt.Sprintf("/api/products/%d/wishlist/status", productID), nil)
	require.Equal(t, http.StatusOK, status, string(data))
	statusBody := &response.WebResponse[dto.WishlistStatusResponse]{}
	require.NoError(t, json.Unmarshal(data, statusBody))
	require.False(t, statusBody.Data.Wishlisted)

	// Add is idempotent: the second add returns the same row and still one DB row.
	status, data = doWishlistRequest(t, token, http.MethodPost, fmt.Sprintf("/api/products/%d/wishlist", productID), nil)
	require.Equal(t, http.StatusOK, status, string(data))
	addedBody := &response.WebResponse[dto.WishlistItemResponse]{}
	require.NoError(t, json.Unmarshal(data, addedBody))
	addedID := addedBody.Data.ID
	require.NotZero(t, addedID)
	require.Equal(t, productID, addedBody.Data.ProductID)

	status, data = doWishlistRequest(t, token, http.MethodPost, fmt.Sprintf("/api/products/%d/wishlist", productID), nil)
	require.Equal(t, http.StatusOK, status, string(data))
	secondBody := &response.WebResponse[dto.WishlistItemResponse]{}
	require.NoError(t, json.Unmarshal(data, secondBody))
	require.Equal(t, addedID, secondBody.Data.ID)

	var count int64
	require.NoError(t, db.Model(&entity.WishlistItem{}).Where("product_id = ?", productID).Count(&count).Error)
	require.Equal(t, int64(1), count)

	// Status flips true and the list hydrates the live product.
	status, data = doWishlistRequest(t, token, http.MethodGet, fmt.Sprintf("/api/products/%d/wishlist/status", productID), nil)
	require.Equal(t, http.StatusOK, status, string(data))
	require.NoError(t, json.Unmarshal(data, statusBody))
	require.True(t, statusBody.Data.Wishlisted)

	status, data = doWishlistRequest(t, token, http.MethodGet, "/api/wishlist", nil)
	require.Equal(t, http.StatusOK, status, string(data))
	listBody := &response.WebResponse[dto.ListWishlistResponse]{}
	require.NoError(t, json.Unmarshal(data, listBody))
	require.Len(t, listBody.Data.Items, 1)
	require.NotNil(t, listBody.Data.Items[0].Product)
	require.Equal(t, "Phone X", listBody.Data.Items[0].Product.Name)

	// Other users see an empty wishlist.
	registerUser(t, "bob", defaultUserPassword, "Bob")
	bobToken := loginUser(t, "bob", defaultUserPassword)
	status, data = doWishlistRequest(t, bobToken, http.MethodGet, "/api/wishlist", nil)
	require.Equal(t, http.StatusOK, status, string(data))
	require.NoError(t, json.Unmarshal(data, listBody))
	require.Empty(t, listBody.Data.Items)

	// Remove is idempotent and empties the list.
	status, _ = doWishlistRequest(t, token, http.MethodDelete, fmt.Sprintf("/api/products/%d/wishlist", productID), nil)
	require.Equal(t, http.StatusOK, status)
	status, _ = doWishlistRequest(t, token, http.MethodDelete, fmt.Sprintf("/api/products/%d/wishlist", productID), nil)
	require.Equal(t, http.StatusOK, status)

	status, data = doWishlistRequest(t, token, http.MethodGet, "/api/wishlist", nil)
	require.Equal(t, http.StatusOK, status, string(data))
	require.NoError(t, json.Unmarshal(data, listBody))
	require.Empty(t, listBody.Data.Items)

	// Unknown product and bad id handling.
	status, _ = doWishlistRequest(t, token, http.MethodPost, "/api/products/999999999/wishlist", nil)
	require.Equal(t, http.StatusNotFound, status)
	status, _ = doWishlistRequest(t, token, http.MethodGet, "/api/products/999999999/wishlist/status", nil)
	require.Equal(t, http.StatusNotFound, status)
	status, _ = doWishlistRequest(t, token, http.MethodPost, "/api/products/abc/wishlist", nil)
	require.Equal(t, http.StatusBadRequest, status)

	// Wishlist requires auth.
	status, _ = doWishlistRequest(t, "", http.MethodPost, fmt.Sprintf("/api/products/%d/wishlist", productID), nil)
	require.Equal(t, http.StatusUnauthorized, status)
	status, _ = doWishlistRequest(t, "", http.MethodGet, "/api/wishlist", nil)
	require.Equal(t, http.StatusUnauthorized, status)
	status, _ = doWishlistRequest(t, "", http.MethodGet, fmt.Sprintf("/api/products/%d/wishlist/status", productID), nil)
	require.Equal(t, http.StatusUnauthorized, status)
}

func TestSellerFollowFlow(t *testing.T) {
	ClearAll()

	ownerToken := registerAndLoginDefaultUser(t)
	owner := GetFirstUser(t)
	ownerID := owner.ID

	registerUser(t, "seller", defaultUserPassword, "Seller One")
	sellerToken := loginUser(t, "seller", defaultUserPassword)
	_ = sellerToken
	// Resolve the seller id from the users table (newest user after clear).
	seller := &entity.User{}
	require.NoError(t, db.Where("username = ?", "seller").First(seller).Error)
	sellerID := seller.ID

	// Self-follow is a bad request.
	status, _ := doWishlistRequest(t, ownerToken, http.MethodPost, fmt.Sprintf("/api/users/%d/follow", ownerID), nil)
	require.Equal(t, http.StatusBadRequest, status)

	// Status starts false for a known seller.
	status, data := doWishlistRequest(t, ownerToken, http.MethodGet, fmt.Sprintf("/api/users/%d/follow/status", sellerID), nil)
	require.Equal(t, http.StatusOK, status, string(data))
	statusBody := &response.WebResponse[dto.SellerFollowStatusResponse]{}
	require.NoError(t, json.Unmarshal(data, statusBody))
	require.False(t, statusBody.Data.Following)

	// Follow is idempotent: second follow returns the same row, still one DB row.
	status, data = doWishlistRequest(t, ownerToken, http.MethodPost, fmt.Sprintf("/api/users/%d/follow", sellerID), nil)
	require.Equal(t, http.StatusOK, status, string(data))
	followBody := &response.WebResponse[dto.SellerFollowResponse]{}
	require.NoError(t, json.Unmarshal(data, followBody))
	followID := followBody.Data.ID
	require.NotZero(t, followID)
	require.Equal(t, ownerID, followBody.Data.FollowerID)
	require.Equal(t, sellerID, followBody.Data.FollowingID)

	status, data = doWishlistRequest(t, ownerToken, http.MethodPost, fmt.Sprintf("/api/users/%d/follow", sellerID), nil)
	require.Equal(t, http.StatusOK, status, string(data))
	require.NoError(t, json.Unmarshal(data, followBody))
	require.Equal(t, followID, followBody.Data.ID)

	var count int64
	require.NoError(t, db.Model(&entity.SellerFollow{}).Where("following_id = ?", sellerID).Count(&count).Error)
	require.Equal(t, int64(1), count)

	// Status flips true; public lists hydrate without email fields.
	status, data = doWishlistRequest(t, ownerToken, http.MethodGet, fmt.Sprintf("/api/users/%d/follow/status", sellerID), nil)
	require.Equal(t, http.StatusOK, status, string(data))
	require.NoError(t, json.Unmarshal(data, statusBody))
	require.True(t, statusBody.Data.Following)

	status, data = doWishlistRequest(t, "", http.MethodGet, fmt.Sprintf("/api/users/%d/followers", sellerID), nil)
	require.Equal(t, http.StatusOK, status, string(data))
	followersBody := &response.WebResponse[dto.ListSellerFollowersResponse]{}
	require.NoError(t, json.Unmarshal(data, followersBody))
	require.Len(t, followersBody.Data.Items, 1)
	require.Equal(t, ownerID, followersBody.Data.Items[0].ID)
	require.NotContains(t, string(data), "@example.com")
	assert.NotContains(t, string(data), "email")

	status, data = doWishlistRequest(t, "", http.MethodGet, fmt.Sprintf("/api/users/%d/following", ownerID), nil)
	require.Equal(t, http.StatusOK, status, string(data))
	followingBody := &response.WebResponse[dto.ListSellerFollowingResponse]{}
	require.NoError(t, json.Unmarshal(data, followingBody))
	require.Len(t, followingBody.Data.Items, 1)
	require.Equal(t, sellerID, followingBody.Data.Items[0].ID)
	require.Equal(t, "seller", followingBody.Data.Items[0].Username)

	// Unfollow is idempotent and empties the following list.
	status, _ = doWishlistRequest(t, ownerToken, http.MethodDelete, fmt.Sprintf("/api/users/%d/follow", sellerID), nil)
	require.Equal(t, http.StatusOK, status)
	status, _ = doWishlistRequest(t, ownerToken, http.MethodDelete, fmt.Sprintf("/api/users/%d/follow", sellerID), nil)
	require.Equal(t, http.StatusOK, status)

	status, data = doWishlistRequest(t, "", http.MethodGet, fmt.Sprintf("/api/users/%d/following", ownerID), nil)
	require.Equal(t, http.StatusOK, status, string(data))
	require.NoError(t, json.Unmarshal(data, followingBody))
	require.Empty(t, followingBody.Data.Items)

	// Unknown seller handling.
	status, _ = doWishlistRequest(t, ownerToken, http.MethodPost, "/api/users/999999999/follow", nil)
	require.Equal(t, http.StatusNotFound, status)
	status, _ = doWishlistRequest(t, ownerToken, http.MethodGet, "/api/users/999999999/follow/status", nil)
	require.Equal(t, http.StatusNotFound, status)
	status, _ = doWishlistRequest(t, "", http.MethodGet, "/api/users/999999999/followers", nil)
	require.Equal(t, http.StatusNotFound, status)
	status, _ = doWishlistRequest(t, ownerToken, http.MethodPost, "/api/users/abc/follow", nil)
	require.Equal(t, http.StatusBadRequest, status)

	// Follow writes and status require auth; lists are public.
	status, _ = doWishlistRequest(t, "", http.MethodPost, fmt.Sprintf("/api/users/%d/follow", sellerID), nil)
	require.Equal(t, http.StatusUnauthorized, status)
	status, _ = doWishlistRequest(t, "", http.MethodGet, fmt.Sprintf("/api/users/%d/follow/status", sellerID), nil)
	require.Equal(t, http.StatusUnauthorized, status)
	status, _ = doWishlistRequest(t, "", http.MethodGet, fmt.Sprintf("/api/users/%d/followers", sellerID), nil)
	require.Equal(t, http.StatusOK, status)
}
