package e2etest

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"testing"
	"time"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/inbound/http/response"
	"github.com/stretchr/testify/require"
)

// searchImages calls GET /api/images/_search and returns the page. A non-200
// leaves Data empty so callers can assert on emptiness.
func searchImages(t *testing.T, token, query string, extraQuery string) dto.SearchImagesResponse {
	t.Helper()

	searchURL := fmt.Sprintf("%s/api/images/_search?q=%s", baseURL, url.QueryEscape(query))
	if extraQuery != "" {
		searchURL += "&" + extraQuery
	}

	req, err := http.NewRequest(http.MethodGet, searchURL, nil)
	require.Nil(t, err)
	req.Header.Set("Authorization", bearerToken(token))

	res, err := http.DefaultClient.Do(req)
	require.Nil(t, err)
	defer requireNil(t, res.Body.Close)

	if res.StatusCode != http.StatusOK {
		return dto.SearchImagesResponse{}
	}

	respBody := &response.WebResponse[dto.SearchImagesResponse]{}
	require.Nil(t, json.NewDecoder(res.Body).Decode(respBody))
	return respBody.Data
}

// waitForImageInSearch polls until the image appears in caption search results.
// Captions are indexed asynchronously through Kafka, so the document is not
// searchable the instant the upload is confirmed.
func waitForImageInSearch(t *testing.T, token, query string, imageID int64) dto.SearchImagesResponse {
	t.Helper()

	deadline := time.Now().Add(15 * time.Second)
	var page dto.SearchImagesResponse
	for {
		page = searchImages(t, token, query, "")
		for _, image := range page.Data {
			if image.ID == imageID {
				return page
			}
		}
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for image %d to appear in search for %q", imageID, query)
		}
		time.Sleep(300 * time.Millisecond)
	}
}

func containsImageID(page dto.SearchImagesResponse, imageID int64) bool {
	for _, image := range page.Data {
		if image.ID == imageID {
			return true
		}
	}
	return false
}

func TestSearchImagesByCaption(t *testing.T) {
	ClearAll()

	token := registerAndLoginDefaultUser(t)

	coffeeID := uploadImageWithCaption(t, token, "morning coffee ritual")
	beachID := uploadImageWithCaption(t, token, "sunset at the beach")

	page := waitForImageInSearch(t, token, "coffee", coffeeID)
	require.True(t, containsImageID(page, coffeeID))

	// An unrelated caption must not match the "coffee" query.
	require.False(t, containsImageID(page, beachID))
}

func TestSearchImagesByCaption_Fuzzy(t *testing.T) {
	ClearAll()

	token := registerAndLoginDefaultUser(t)

	coffeeID := uploadImageWithCaption(t, token, "morning coffee ritual")
	waitForImageInSearch(t, token, "coffee", coffeeID)

	// One typo should still match with AUTO fuzziness.
	page := waitForImageInSearch(t, token, "cofee", coffeeID)
	require.True(t, containsImageID(page, coffeeID))
}

func TestSearchImagesByCaption_NoMatch(t *testing.T) {
	ClearAll()

	token := registerAndLoginDefaultUser(t)

	uploadImageWithCaption(t, token, "morning coffee ritual")

	page := searchImages(t, token, "zzznomatchzzz", "")
	require.Empty(t, page.Data)
	require.Empty(t, page.NextCursor)
}

func TestSearchImagesByCaption_EmptyQueryRejected(t *testing.T) {
	ClearAll()

	token := registerAndLoginDefaultUser(t)

	searchURL := baseURL + "/api/images/_search"
	req, err := http.NewRequest(http.MethodGet, searchURL, nil)
	require.Nil(t, err)
	req.Header.Set("Authorization", bearerToken(token))

	res, err := http.DefaultClient.Do(req)
	require.Nil(t, err)
	defer requireNil(t, res.Body.Close)

	require.Equal(t, http.StatusBadRequest, res.StatusCode)
}

func TestSearchImagesByCaption_Pagination(t *testing.T) {
	ClearAll()

	token := registerAndLoginDefaultUser(t)

	firstID := uploadImageWithCaption(t, token, "coffee first post")
	secondID := uploadImageWithCaption(t, token, "coffee second post")

	waitForImageInSearch(t, token, "coffee", firstID)
	waitForImageInSearch(t, token, "coffee", secondID)

	// Page size 1 must return exactly one hit plus a cursor for the next page.
	pageOne := searchImages(t, token, "coffee", "limit=1")
	require.Len(t, pageOne.Data, 1)
	require.NotEmpty(t, pageOne.NextCursor)

	// Following the cursor must reach the other post without repeating it.
	pageTwo := searchImages(t, token, "coffee", "limit=1&cursor="+url.QueryEscape(pageOne.NextCursor))
	require.Len(t, pageTwo.Data, 1)
	require.NotEqual(t, pageOne.Data[0].ID, pageTwo.Data[0].ID)

	both := map[int64]bool{pageOne.Data[0].ID: true, pageTwo.Data[0].ID: true}
	require.True(t, both[firstID] || both[secondID])
}
