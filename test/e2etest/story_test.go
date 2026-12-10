package e2etest

import (
	"bytes"
	"encoding/json"
	"net/http"
	"strconv"
	"testing"
	"time"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/internal/inbound/http/response"
	"github.com/stretchr/testify/require"
)

var storyImageBytes = []byte("\xff\xd8\xff\xe0story-image-bytes")

// createStory runs the real flow: presign through the images endpoint, PUT the
// bytes to S3, then create the story from the returned key.
func createStory(t *testing.T, token, filename string) dto.StoryResponse {
	t.Helper()

	presigned := presignImage(t, token, filename)
	putToPresignedURL(t, presigned.UploadURL, "image/jpeg", storyImageBytes)

	reqBody := dto.CreateStoryRequest{Key: presigned.Key}
	bodyJson, err := json.Marshal(reqBody)
	require.Nil(t, err)

	req, err := http.NewRequest(http.MethodPost, baseURL+"/api/stories", bytes.NewReader(bodyJson))
	require.Nil(t, err)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", bearerToken(token))

	res, err := http.DefaultClient.Do(req)
	require.Nil(t, err)
	defer requireNil(t, res.Body.Close)
	require.Equal(t, http.StatusOK, res.StatusCode)

	respBody := &response.WebResponse[dto.StoryResponse]{}
	require.Nil(t, json.NewDecoder(res.Body).Decode(respBody))
	require.NotEmpty(t, respBody.Data.ID)
	require.NotEmpty(t, respBody.Data.ImageURL)
	return respBody.Data
}

func listStories(t *testing.T, token string) dto.StoriesResponse {
	t.Helper()

	req, err := http.NewRequest(http.MethodGet, baseURL+"/api/stories", nil)
	require.Nil(t, err)
	req.Header.Set("Authorization", bearerToken(token))

	res, err := http.DefaultClient.Do(req)
	require.Nil(t, err)
	defer requireNil(t, res.Body.Close)
	require.Equal(t, http.StatusOK, res.StatusCode)

	respBody := &response.WebResponse[dto.StoriesResponse]{}
	require.Nil(t, json.NewDecoder(res.Body).Decode(respBody))
	return respBody.Data
}

func getUserStories(t *testing.T, token string, userID int64) dto.UserStoriesResponse {
	t.Helper()

	url := baseURL + "/api/stories/" + strconv.FormatInt(userID, 10)
	req, err := http.NewRequest(http.MethodGet, url, nil)
	require.Nil(t, err)
	req.Header.Set("Authorization", bearerToken(token))

	res, err := http.DefaultClient.Do(req)
	require.Nil(t, err)
	defer requireNil(t, res.Body.Close)
	require.Equal(t, http.StatusOK, res.StatusCode)

	respBody := &response.WebResponse[dto.UserStoriesResponse]{}
	require.Nil(t, json.NewDecoder(res.Body).Decode(respBody))
	return respBody.Data
}

func deleteStory(t *testing.T, token string, storyID int64) int {
	t.Helper()

	url := baseURL + "/api/stories/" + strconv.FormatInt(storyID, 10)
	req, err := http.NewRequest(http.MethodDelete, url, nil)
	require.Nil(t, err)
	req.Header.Set("Authorization", bearerToken(token))

	res, err := http.DefaultClient.Do(req)
	require.Nil(t, err)
	defer requireNil(t, res.Body.Close)
	return res.StatusCode
}

func newStoryTestUser(t *testing.T, prefix string) (token string, user *entity.User) {
	t.Helper()

	username := prefix + strconv.FormatInt(time.Now().UnixNano(), 10)
	token = registerAndLoginUser(t, username, "rahasia12345", prefix)

	user = &entity.User{}
	require.Nil(t, db.Where("username = ?", username).First(user).Error)
	return token, user
}

func TestStoryLifecycle(t *testing.T) {
	ClearAll()

	tokenA, userA := newStoryTestUser(t, "storya")
	tokenB, userB := newStoryTestUser(t, "storyb")

	storyA := createStory(t, tokenA, "a.jpg")
	storyB := createStory(t, tokenB, "b.jpg")

	require.Equal(t, userA.ID, storyA.UserID)
	require.WithinDuration(t, time.Now().Add(24*time.Hour), storyA.ExpiresAt, 2*time.Minute)

	// B is not followed yet, so A's tray holds only A.
	tray := listStories(t, tokenA)
	require.Len(t, tray.Groups, 1)
	require.Equal(t, userA.ID, tray.Groups[0].UserID)
	require.Len(t, tray.Groups[0].Stories, 1)
	require.Equal(t, storyA.ID, tray.Groups[0].Stories[0].ID)

	followUser(t, tokenA, userB.ID)

	tray = listStories(t, tokenA)
	require.Len(t, tray.Groups, 2)
	require.Equal(t, userB.ID, tray.Groups[0].UserID)
	require.Equal(t, userB.Username, tray.Groups[0].Username)
	require.Len(t, tray.Groups[0].Stories, 1)
	require.Equal(t, storyB.ID, tray.Groups[0].Stories[0].ID)
	require.Equal(t, userA.ID, tray.Groups[1].UserID)

	bStories := getUserStories(t, tokenA, userB.ID)
	require.Len(t, bStories.Stories, 1)
	require.Equal(t, storyB.ID, bStories.Stories[0].ID)

	// Only the author may delete.
	require.Equal(t, http.StatusForbidden, deleteStory(t, tokenA, storyB.ID))

	require.Equal(t, http.StatusOK, deleteStory(t, tokenB, storyB.ID))
	require.Empty(t, getUserStories(t, tokenA, userB.ID).Stories)

	// A deleted story is gone, not just hidden from listings.
	require.Equal(t, http.StatusNotFound, deleteStory(t, tokenB, storyB.ID))
}

func TestStoryExpiredIsHidden(t *testing.T) {
	ClearAll()

	token, user := newStoryTestUser(t, "storyexp")
	story := createStory(t, token, "exp.jpg")

	require.Nil(t, db.Model(&entity.Story{}).
		Where("id = ?", story.ID).
		Update("expires_at", time.Now().Add(-time.Minute)).Error)

	require.Empty(t, getUserStories(t, token, user.ID).Stories)
	require.Empty(t, listStories(t, token).Groups)

	// An expired story is still deletable by its author.
	require.Equal(t, http.StatusOK, deleteStory(t, token, story.ID))
}

func TestCreateStoryRejectsKeyOfAnotherUser(t *testing.T) {
	ClearAll()

	tokenA, _ := newStoryTestUser(t, "storyka")
	tokenB, _ := newStoryTestUser(t, "storykb")

	presigned := presignImage(t, tokenB, "not-a.jpg")
	putToPresignedURL(t, presigned.UploadURL, "image/jpeg", storyImageBytes)

	bodyJson, err := json.Marshal(dto.CreateStoryRequest{Key: presigned.Key})
	require.Nil(t, err)

	req, err := http.NewRequest(http.MethodPost, baseURL+"/api/stories", bytes.NewReader(bodyJson))
	require.Nil(t, err)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", bearerToken(tokenA))

	res, err := http.DefaultClient.Do(req)
	require.Nil(t, err)
	defer requireNil(t, res.Body.Close)
	require.Equal(t, http.StatusForbidden, res.StatusCode)
}
