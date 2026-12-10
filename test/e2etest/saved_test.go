package e2etest

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"testing"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/internal/inbound/http/response"
	"github.com/stretchr/testify/require"
)

// saveImage sends POST /api/images/_save and returns the response status.
func saveImage(t *testing.T, token string, imageID int64) int {
	t.Helper()

	bodyJSON, err := json.Marshal(dto.SaveImageRequest{ImageID: imageID})
	require.Nil(t, err)

	req, err := http.NewRequest(http.MethodPost, baseURL+"/api/images/_save", bytes.NewReader(bodyJSON))
	require.Nil(t, err)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", bearerToken(token))

	res, err := http.DefaultClient.Do(req)
	require.Nil(t, err)
	defer requireNil(t, res.Body.Close)
	return res.StatusCode
}

// unsaveImage sends DELETE /api/images/:imageId/save and returns the status.
func unsaveImage(t *testing.T, token string, imageID int64) int {
	t.Helper()

	req, err := http.NewRequest(http.MethodDelete, fmt.Sprintf("%s/api/images/%d/save", baseURL, imageID), nil)
	require.Nil(t, err)
	req.Header.Set("Authorization", bearerToken(token))

	res, err := http.DefaultClient.Do(req)
	require.Nil(t, err)
	defer requireNil(t, res.Body.Close)
	return res.StatusCode
}

// getSaved fetches the current user's saved images. query includes the leading ?.
func getSaved(t *testing.T, token, query string) dto.SavedPostsResponse {
	t.Helper()

	req, err := http.NewRequest(http.MethodGet, baseURL+"/api/saved"+query, nil)
	require.Nil(t, err)
	req.Header.Set("Authorization", bearerToken(token))

	res, err := http.DefaultClient.Do(req)
	require.Nil(t, err)
	defer requireNil(t, res.Body.Close)
	require.Equal(t, http.StatusOK, res.StatusCode)

	respBody := &response.WebResponse[dto.SavedPostsResponse]{}
	require.Nil(t, json.NewDecoder(res.Body).Decode(respBody))
	return respBody.Data
}

func TestSavedPosts_Lifecycle(t *testing.T) {
	ClearAll()

	token := registerAndLoginDefaultUser(t)
	firstImageID := uploadImage(t, token)
	secondImageID := uploadImage(t, token)

	// Saving is idempotent.
	require.Equal(t, http.StatusOK, saveImage(t, token, firstImageID))
	require.Equal(t, http.StatusOK, saveImage(t, token, firstImageID))

	// Saving must not touch like/comment counts.
	savedImage := &entity.Image{}
	require.Nil(t, db.First(savedImage, firstImageID).Error)
	require.Zero(t, savedImage.LikeCount)
	require.Zero(t, savedImage.CommentCount)

	require.Equal(t, http.StatusOK, saveImage(t, token, secondImageID))

	// Newest saved first.
	page := getSaved(t, token, "")
	require.Len(t, page.Data, 2)
	require.Equal(t, secondImageID, page.Data[0].ID)
	require.Equal(t, firstImageID, page.Data[1].ID)
	require.Empty(t, page.NextCursor)

	// Another user cannot see these saves.
	otherToken := registerAndLoginUser(t, "savedother", "rahasia12345", "Other User")
	otherPage := getSaved(t, otherToken, "")
	require.Empty(t, otherPage.Data)

	// Cannot save an image that does not exist.
	require.Equal(t, http.StatusNotFound, saveImage(t, token, 999999999))

	// Unsave is idempotent and only removes the current user's save.
	require.Equal(t, http.StatusOK, unsaveImage(t, token, firstImageID))
	require.Equal(t, http.StatusOK, unsaveImage(t, token, firstImageID))

	page = getSaved(t, token, "")
	require.Len(t, page.Data, 1)
	require.Equal(t, secondImageID, page.Data[0].ID)

	// The other user still has nothing saved.
	require.Empty(t, getSaved(t, otherToken, "").Data)
}

func TestSavedPosts_DeletedImageOmitted(t *testing.T) {
	ClearAll()

	token := registerAndLoginDefaultUser(t)
	keptImageID := uploadImage(t, token)
	deletedImageID := uploadImage(t, token)

	require.Equal(t, http.StatusOK, saveImage(t, token, keptImageID))
	require.Equal(t, http.StatusOK, saveImage(t, token, deletedImageID))

	req, err := http.NewRequest(http.MethodDelete, fmt.Sprintf("%s/api/images/%d", baseURL, deletedImageID), nil)
	require.Nil(t, err)
	req.Header.Set("Authorization", bearerToken(token))
	res, err := http.DefaultClient.Do(req)
	require.Nil(t, err)
	defer requireNil(t, res.Body.Close)
	require.Equal(t, http.StatusOK, res.StatusCode)

	page := getSaved(t, token, "")
	require.Len(t, page.Data, 1)
	require.Equal(t, keptImageID, page.Data[0].ID)
}

func TestSavedPosts_Pagination(t *testing.T) {
	ClearAll()

	token := registerAndLoginDefaultUser(t)
	imageIDs := []int64{
		uploadImage(t, token),
		uploadImage(t, token),
		uploadImage(t, token),
	}
	for _, imageID := range imageIDs {
		require.Equal(t, http.StatusOK, saveImage(t, token, imageID))
	}

	firstPage := getSaved(t, token, "?limit=2")
	require.Len(t, firstPage.Data, 2)
	require.Equal(t, imageIDs[2], firstPage.Data[0].ID)
	require.Equal(t, imageIDs[1], firstPage.Data[1].ID)
	require.NotEmpty(t, firstPage.NextCursor)

	secondPage := getSaved(t, token, "?limit=2&cursor="+url.QueryEscape(firstPage.NextCursor))
	require.Len(t, secondPage.Data, 1)
	require.Equal(t, imageIDs[0], secondPage.Data[0].ID)
	require.Empty(t, secondPage.NextCursor)
}

func TestSavedPosts_RequiresAuth(t *testing.T) {
	ClearAll()

	req, err := http.NewRequest(http.MethodGet, baseURL+"/api/saved", nil)
	require.Nil(t, err)
	res, err := http.DefaultClient.Do(req)
	require.Nil(t, err)
	defer requireNil(t, res.Body.Close)

	require.Equal(t, http.StatusUnauthorized, res.StatusCode)
}
