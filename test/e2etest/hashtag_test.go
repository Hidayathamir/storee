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

// patchImageCaption sends PATCH /api/images/:imageId and returns the status.
func patchImageCaption(t *testing.T, token string, imageID int64, caption string) int {
	t.Helper()

	bodyJSON, err := json.Marshal(dto.UpdateImageRequest{Caption: caption})
	require.Nil(t, err)

	req, err := http.NewRequest(http.MethodPatch, fmt.Sprintf("%s/api/images/%d", baseURL, imageID), bytes.NewReader(bodyJSON))
	require.Nil(t, err)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", bearerToken(token))

	res, err := http.DefaultClient.Do(req)
	require.Nil(t, err)
	defer requireNil(t, res.Body.Close)
	return res.StatusCode
}

// deleteImage sends DELETE /api/images/:imageId and returns the status.
func deleteImage(t *testing.T, token string, imageID int64) int {
	t.Helper()

	req, err := http.NewRequest(http.MethodDelete, fmt.Sprintf("%s/api/images/%d", baseURL, imageID), nil)
	require.Nil(t, err)
	req.Header.Set("Authorization", bearerToken(token))

	res, err := http.DefaultClient.Do(req)
	require.Nil(t, err)
	defer requireNil(t, res.Body.Close)
	return res.StatusCode
}

// getTagPage fetches GET /api/hashtags/:tag/images and returns the status plus
// the decoded body (empty on a non-200).
func getTagPage(t *testing.T, token, tag, query string) (int, dto.HashtagImagesResponse) {
	t.Helper()

	target := fmt.Sprintf("%s/api/hashtags/%s/images%s", baseURL, url.PathEscape(tag), query)
	req, err := http.NewRequest(http.MethodGet, target, nil)
	require.Nil(t, err)
	req.Header.Set("Authorization", bearerToken(token))

	res, err := http.DefaultClient.Do(req)
	require.Nil(t, err)
	defer requireNil(t, res.Body.Close)

	respBody := &response.WebResponse[dto.HashtagImagesResponse]{}
	if res.StatusCode == http.StatusOK {
		require.Nil(t, json.NewDecoder(res.Body).Decode(respBody))
		return res.StatusCode, respBody.Data
	}
	return res.StatusCode, dto.HashtagImagesResponse{}
}

// storedTags returns the tag names linked to an image, read from the database.
func storedTags(t *testing.T, imageID int64) []string {
	t.Helper()

	var names []string
	err := db.Table("hashtags").
		Select("hashtags.name").
		Joins("JOIN image_hashtags ON image_hashtags.hashtag_id = hashtags.id").
		Where("image_hashtags.image_id = ?", imageID).
		Order("hashtags.name").
		Pluck("hashtags.name", &names).Error
	require.Nil(t, err)
	return names
}

func TestHashtags_Lifecycle(t *testing.T) {
	ClearAll()

	token := registerAndLoginDefaultUser(t)

	// Mixed case and repeats collapse into one tag; invalid candidates are
	// ignored; a plain "#" is not a tag.
	imageID := uploadImageWithCaption(t, token, "Sunset at the #Beach #beach #Sunset #123 #")
	require.Equal(t, []string{"beach", "sunset"}, storedTags(t, imageID))

	// The tag page lists the image, newest first, under the normalized tag.
	status, page := getTagPage(t, token, "beach", "")
	require.Equal(t, http.StatusOK, status)
	require.Equal(t, "beach", page.Tag)
	require.Len(t, page.Data, 1)
	require.Equal(t, imageID, page.Data[0].ID)

	// A different case addresses the same tag.
	status, page = getTagPage(t, token, "BEACH", "")
	require.Equal(t, http.StatusOK, status)
	require.Len(t, page.Data, 1)
	require.Equal(t, imageID, page.Data[0].ID)

	// A tag nobody ever used is a 404, not an empty page.
	status, _ = getTagPage(t, token, "nevertagged", "")
	require.Equal(t, http.StatusNotFound, status)

	// Editing the caption replaces the links: beach is gone, mountains is new.
	require.Equal(t, http.StatusOK, patchImageCaption(t, token, imageID, "Now in the #Mountains"))
	require.Equal(t, []string{"mountains"}, storedTags(t, imageID))

	status, page = getTagPage(t, token, "mountains", "")
	require.Equal(t, http.StatusOK, status)
	require.Len(t, page.Data, 1)
	require.Equal(t, imageID, page.Data[0].ID)

	// The old tag row survives with no images (a tag is not owned by a post).
	status, page = getTagPage(t, token, "beach", "")
	require.Equal(t, http.StatusOK, status)
	require.Empty(t, page.Data)

	// Deleting the image drops its links and leaves the tag row in place.
	require.Equal(t, http.StatusOK, deleteImage(t, token, imageID))
	require.Empty(t, storedTags(t, imageID))

	status, page = getTagPage(t, token, "mountains", "")
	require.Equal(t, http.StatusOK, status)
	require.Empty(t, page.Data)

	var hashtagCount int64
	require.Nil(t, db.Model(&entity.Hashtag{}).Count(&hashtagCount).Error)
	// Three tags were created over the image's lifetime; none is deleted with
	// the image, only the links are.
	require.EqualValues(t, 3, hashtagCount)
}

func TestHashtags_EmptyCaptionKeepsNoLinks(t *testing.T) {
	ClearAll()

	token := registerAndLoginDefaultUser(t)
	imageID := uploadImage(t, token)

	require.Empty(t, storedTags(t, imageID))
}

func TestHashtags_Pagination(t *testing.T) {
	ClearAll()

	token := registerAndLoginDefaultUser(t)

	var imageIDs []int64
	for i := 0; i < 3; i++ {
		imageIDs = append(imageIDs, uploadImageWithCaption(t, token, fmt.Sprintf("post number %d #travel", i)))
	}

	status, first := getTagPage(t, token, "travel", "?limit=2")
	require.Equal(t, http.StatusOK, status)
	require.Len(t, first.Data, 2)
	require.NotEmpty(t, first.NextCursor)

	// Newest first: the third post, then the second.
	require.Equal(t, imageIDs[2], first.Data[0].ID)
	require.Equal(t, imageIDs[1], first.Data[1].ID)

	status, second := getTagPage(t, token, "travel", fmt.Sprintf("?limit=2&cursor=%s", url.QueryEscape(first.NextCursor)))
	require.Equal(t, http.StatusOK, status)
	require.Len(t, second.Data, 1)
	require.Equal(t, imageIDs[0], second.Data[0].ID)
	require.Empty(t, second.NextCursor)
}

func TestHashtags_InvalidTagIsBadRequest(t *testing.T) {
	ClearAll()

	token := registerAndLoginDefaultUser(t)

	status, _ := getTagPage(t, token, "123", "")
	require.Equal(t, http.StatusBadRequest, status)
}
