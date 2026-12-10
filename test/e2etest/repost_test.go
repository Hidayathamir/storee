package e2etest

import (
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

// repostImage sends POST /api/images/:imageId/_repost and returns the status.
func repostImage(t *testing.T, token string, imageID int64) int {
	t.Helper()

	req, err := http.NewRequest(http.MethodPost, fmt.Sprintf("%s/api/images/%d/_repost", baseURL, imageID), nil)
	require.Nil(t, err)
	req.Header.Set("Authorization", bearerToken(token))

	res, err := http.DefaultClient.Do(req)
	require.Nil(t, err)
	defer requireNil(t, res.Body.Close)
	return res.StatusCode
}

// unrepostImage sends DELETE /api/images/:imageId/_repost and returns the status.
func unrepostImage(t *testing.T, token string, imageID int64) int {
	t.Helper()

	req, err := http.NewRequest(http.MethodDelete, fmt.Sprintf("%s/api/images/%d/_repost", baseURL, imageID), nil)
	require.Nil(t, err)
	req.Header.Set("Authorization", bearerToken(token))

	res, err := http.DefaultClient.Do(req)
	require.Nil(t, err)
	defer requireNil(t, res.Body.Close)
	return res.StatusCode
}

// getUserReposts fetches the user's reposts. query includes the leading ?.
func getUserReposts(t *testing.T, token string, userID int64, query string) dto.RepostsResponse {
	t.Helper()

	req, err := http.NewRequest(http.MethodGet, fmt.Sprintf("%s/api/users/%d/reposts%s", baseURL, userID, query), nil)
	require.Nil(t, err)
	req.Header.Set("Authorization", bearerToken(token))

	res, err := http.DefaultClient.Do(req)
	require.Nil(t, err)
	defer requireNil(t, res.Body.Close)
	require.Equal(t, http.StatusOK, res.StatusCode)

	respBody := &response.WebResponse[dto.RepostsResponse]{}
	require.Nil(t, json.NewDecoder(res.Body).Decode(respBody))
	return respBody.Data
}

// getUserImages fetches the user's profile grid. query includes the leading ?.
func getUserImages(t *testing.T, token string, userID int64, query string) dto.UserImagesResponse {
	t.Helper()

	req, err := http.NewRequest(http.MethodGet, fmt.Sprintf("%s/api/users/%d/images%s", baseURL, userID, query), nil)
	require.Nil(t, err)
	req.Header.Set("Authorization", bearerToken(token))

	res, err := http.DefaultClient.Do(req)
	require.Nil(t, err)
	defer requireNil(t, res.Body.Close)
	require.Equal(t, http.StatusOK, res.StatusCode)

	respBody := &response.WebResponse[dto.UserImagesResponse]{}
	require.Nil(t, json.NewDecoder(res.Body).Decode(respBody))
	return respBody.Data
}

func userByUsername(t *testing.T, username string) *entity.User {
	t.Helper()

	user := &entity.User{}
	require.Nil(t, db.Where("username = ?", username).Take(user).Error)
	return user
}

func TestReposts_Lifecycle(t *testing.T) {
	ClearAll()

	ownerToken := registerAndLoginDefaultUser(t)
	owner := userByUsername(t, defaultUsername)
	imageID := uploadImage(t, ownerToken)

	reposterToken := registerAndLoginUser(t, "reposter", "reposter12345", "Reposter")
	reposter := userByUsername(t, "reposter")

	// Reposting is idempotent.
	require.Equal(t, http.StatusOK, repostImage(t, reposterToken, imageID))
	require.Equal(t, http.StatusOK, repostImage(t, reposterToken, imageID))

	// A repost references the original and must not touch its counts.
	original := &entity.Image{}
	require.Nil(t, db.First(original, imageID).Error)
	require.Zero(t, original.LikeCount)
	require.Zero(t, original.CommentCount)

	// The owner's grid still shows only their own post.
	ownerGrid := getUserImages(t, ownerToken, owner.ID, "")
	require.Len(t, ownerGrid.Data, 1)
	require.Equal(t, imageID, ownerGrid.Data[0].ID)
	require.Nil(t, ownerGrid.Data[0].RepostedBy)

	// The reposter's grid also surfaces the original, tagged with reposted_by.
	grid := getUserImages(t, reposterToken, reposter.ID, "")
	require.Len(t, grid.Data, 1)
	require.Equal(t, imageID, grid.Data[0].ID)
	require.NotNil(t, grid.Data[0].RepostedBy)
	require.Equal(t, reposter.ID, grid.Data[0].RepostedBy.ID)

	// The dedicated list is newest first and carries reposted_by.
	page := getUserReposts(t, ownerToken, reposter.ID, "")
	require.Len(t, page.Data, 1)
	require.Equal(t, imageID, page.Data[0].ID)
	require.NotNil(t, page.Data[0].RepostedBy)
	require.Equal(t, reposter.ID, page.Data[0].RepostedBy.ID)
	require.Empty(t, page.NextCursor)

	// The owner follows the reposter, so the repost shows up in the feed.
	followUser(t, ownerToken, reposter.ID)
	feed := getFeed(t, ownerToken, "")
	require.Len(t, feed.Data, 1)
	require.Equal(t, imageID, feed.Data[0].ID)
	require.NotNil(t, feed.Data[0].RepostedBy)
	require.Equal(t, reposter.ID, feed.Data[0].RepostedBy.ID)

	// Removing a repost is idempotent.
	require.Equal(t, http.StatusOK, unrepostImage(t, reposterToken, imageID))
	require.Equal(t, http.StatusOK, unrepostImage(t, reposterToken, imageID))

	require.Empty(t, getUserReposts(t, ownerToken, reposter.ID, "").Data)
	require.Empty(t, getUserImages(t, reposterToken, reposter.ID, "").Data)
}

func TestReposts_DeletedImageOmitted(t *testing.T) {
	ClearAll()

	ownerToken := registerAndLoginDefaultUser(t)
	owner := userByUsername(t, defaultUsername)
	deletedImageID := uploadImage(t, ownerToken)

	reposterToken := registerAndLoginUser(t, "reposter2", "reposter12345", "Reposter Two")
	reposter := userByUsername(t, "reposter2")

	require.Equal(t, http.StatusOK, repostImage(t, reposterToken, deletedImageID))
	require.Equal(t, http.StatusOK, deleteImage(t, ownerToken, deletedImageID))

	// A deleted original disappears from both lists.
	require.Empty(t, getUserReposts(t, ownerToken, reposter.ID, "").Data)
	require.Empty(t, getUserImages(t, reposterToken, reposter.ID, "").Data)
	require.Empty(t, getUserImages(t, ownerToken, owner.ID, "").Data)

	// And it cannot be reposted again.
	require.Equal(t, http.StatusNotFound, repostImage(t, reposterToken, deletedImageID))
}

func TestReposts_UnknownImage(t *testing.T) {
	ClearAll()

	token := registerAndLoginDefaultUser(t)
	require.Equal(t, http.StatusNotFound, repostImage(t, token, 999999999))
}

func TestReposts_InvalidPagination(t *testing.T) {
	ClearAll()

	token := registerAndLoginDefaultUser(t)
	user := userByUsername(t, defaultUsername)

	req, err := http.NewRequest(http.MethodGet, fmt.Sprintf("%s/api/users/%d/reposts?cursor=%s", baseURL, user.ID, url.QueryEscape("not-a-cursor")), nil)
	require.Nil(t, err)
	req.Header.Set("Authorization", bearerToken(token))

	res, err := http.DefaultClient.Do(req)
	require.Nil(t, err)
	defer requireNil(t, res.Body.Close)
	require.Equal(t, http.StatusBadRequest, res.StatusCode)
}
