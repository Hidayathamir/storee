package e2etest

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/internal/inbound/http/response"
	"github.com/stretchr/testify/require"
)

func markStorySeen(t *testing.T, token string, storyID int64) int {
	t.Helper()

	url := fmt.Sprintf("%s/api/stories/%d/_seen", baseURL, storyID)
	req, err := http.NewRequest(http.MethodPost, url, nil)
	require.Nil(t, err)
	req.Header.Set("Authorization", bearerToken(token))

	res, err := http.DefaultClient.Do(req)
	require.Nil(t, err)
	defer requireNil(t, res.Body.Close)

	return res.StatusCode
}

func getStoryViewers(t *testing.T, token string, storyID int64, query string) (int, dto.StoryViewersResponse) {
	t.Helper()

	url := fmt.Sprintf("%s/api/stories/%d/viewers%s", baseURL, storyID, query)
	req, err := http.NewRequest(http.MethodGet, url, nil)
	require.Nil(t, err)
	req.Header.Set("Authorization", bearerToken(token))

	res, err := http.DefaultClient.Do(req)
	require.Nil(t, err)
	defer requireNil(t, res.Body.Close)

	respBody := &response.WebResponse[dto.StoryViewersResponse]{}
	if res.StatusCode == http.StatusOK {
		require.Nil(t, json.NewDecoder(res.Body).Decode(respBody))
	}
	return res.StatusCode, respBody.Data
}

func findStoryInTray(t *testing.T, tray dto.StoriesResponse, storyID int64) dto.StoryResponse {
	t.Helper()

	for _, group := range tray.Groups {
		for _, story := range group.Stories {
			if story.ID == storyID {
				return story
			}
		}
	}
	t.Fatalf("story %d not found in tray", storyID)
	return dto.StoryResponse{}
}

func TestStoryViews(t *testing.T) {
	ClearAll()

	tokenA, userA := newStoryTestUser(t, "storyva")
	tokenB, userB := newStoryTestUser(t, "storyvb")
	tokenC, _ := newStoryTestUser(t, "storyvc")

	storyA := createStory(t, tokenA, "views-a.jpg")
	followUser(t, tokenB, userA.ID)
	followUser(t, tokenC, userA.ID)

	// Unseen until the viewer marks it.
	require.False(t, findStoryInTray(t, listStories(t, tokenB), storyA.ID).Seen)

	require.Equal(t, http.StatusOK, markStorySeen(t, tokenB, storyA.ID))
	require.True(t, findStoryInTray(t, listStories(t, tokenB), storyA.ID).Seen)

	// Repeating the call is idempotent: still one viewer.
	require.Equal(t, http.StatusOK, markStorySeen(t, tokenB, storyA.ID))

	status, viewers := getStoryViewers(t, tokenA, storyA.ID, "")
	require.Equal(t, http.StatusOK, status)
	require.Len(t, viewers.Data, 1)
	require.Equal(t, userB.ID, viewers.Data[0].UserID)
	require.Equal(t, userB.Username, viewers.Data[0].Username)
	require.False(t, viewers.Data[0].SeenAt.IsZero())
	require.WithinDuration(t, time.Now(), viewers.Data[0].SeenAt, 2*time.Minute)

	// The author's own mark is a no-op.
	require.Equal(t, http.StatusOK, markStorySeen(t, tokenA, storyA.ID))
	_, viewers = getStoryViewers(t, tokenA, storyA.ID, "")
	require.Len(t, viewers.Data, 1)

	// Only the author may read the viewer list.
	status, _ = getStoryViewers(t, tokenB, storyA.ID, "")
	require.Equal(t, http.StatusForbidden, status)

	// C sees it too; pagination walks newest first.
	require.Equal(t, http.StatusOK, markStorySeen(t, tokenC, storyA.ID))
	status, page1 := getStoryViewers(t, tokenA, storyA.ID, "?limit=1")
	require.Equal(t, http.StatusOK, status)
	require.Len(t, page1.Data, 1)
	require.NotEmpty(t, page1.NextCursor)

	status, page2 := getStoryViewers(t, tokenA, storyA.ID, "?limit=1&cursor="+page1.NextCursor)
	require.Equal(t, http.StatusOK, status)
	require.Len(t, page2.Data, 2-1)
	require.NotEqual(t, page1.Data[0].UserID, page2.Data[0].UserID)

	// An expired story cannot be marked seen, but its author still sees the stats.
	require.Nil(t, db.Model(&entity.Story{}).
		Where("id = ?", storyA.ID).
		Update("expires_at", time.Now().Add(-time.Minute)).Error)
	require.Equal(t, http.StatusNotFound, markStorySeen(t, tokenB, storyA.ID))
	status, viewers = getStoryViewers(t, tokenA, storyA.ID, "")
	require.Equal(t, http.StatusOK, status)
	require.Len(t, viewers.Data, 2)

	// A deleted story is gone for both endpoints.
	require.Equal(t, http.StatusOK, deleteStory(t, tokenA, storyA.ID))
	require.Equal(t, http.StatusNotFound, markStorySeen(t, tokenB, storyA.ID))
	status, _ = getStoryViewers(t, tokenA, storyA.ID, "")
	require.Equal(t, http.StatusNotFound, status)
}

func TestStorySeenIsPerViewer(t *testing.T) {
	ClearAll()

	tokenA, userA := newStoryTestUser(t, "storysa")
	tokenB, _ := newStoryTestUser(t, "storysb")
	tokenC, _ := newStoryTestUser(t, "storysc")

	storyA := createStory(t, tokenA, "per-viewer.jpg")
	followUser(t, tokenB, userA.ID)
	followUser(t, tokenC, userA.ID)

	require.Equal(t, http.StatusOK, markStorySeen(t, tokenB, storyA.ID))

	require.True(t, findStoryInTray(t, listStories(t, tokenB), storyA.ID).Seen)
	require.False(t, findStoryInTray(t, listStories(t, tokenC), storyA.ID).Seen)

	// The author's own story counts as seen without a view row.
	require.True(t, findStoryInTray(t, listStories(t, tokenA), storyA.ID).Seen)
	require.True(t, getUserStories(t, tokenA, userA.ID).Stories[0].Seen)
	require.False(t, getUserStories(t, tokenC, userA.ID).Stories[0].Seen)

	// Marking a missing story is a miss, not a silent success.
	require.Equal(t, http.StatusNotFound, markStorySeen(t, tokenB, 999999999))
}

func TestStoryViewersUnknownStory(t *testing.T) {
	ClearAll()

	token, _ := newStoryTestUser(t, "storyvu")
	status, _ := getStoryViewers(t, token, 999999999, "")
	require.Equal(t, http.StatusNotFound, status)
}

func TestStoryViewsEmptyForNewStory(t *testing.T) {
	ClearAll()

	tokenA, _ := newStoryTestUser(t, "storyda")
	storyA := createStory(t, tokenA, "defaults.jpg")

	// No viewers yet: an empty page, not an error, and no cursor.
	status, viewers := getStoryViewers(t, tokenA, storyA.ID, "")
	require.Equal(t, http.StatusOK, status)
	require.Empty(t, viewers.Data)
	require.Empty(t, viewers.NextCursor)
	require.Equal(t, int64(0), countStoryViews(t, storyA.ID))
}

func countStoryViews(t *testing.T, storyID int64) int64 {
	t.Helper()

	var total int64
	require.Nil(t, db.Model(&entity.StoryView{}).Where("story_id = ?", storyID).Count(&total).Error)
	return total
}
