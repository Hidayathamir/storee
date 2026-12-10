package e2etest

import (
	"bytes"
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

func uploadImageWithTags(t *testing.T, token, caption string, tags dto.ImageTagInputList, taggedUserIDs []int64) int64 {
	t.Helper()

	presigned := presignImage(t, token, "tagged.jpg")
	putToPresignedURL(t, presigned.UploadURL, "image/jpeg", []byte("dummy image content"))

	bodyJSON, err := json.Marshal(dto.ConfirmUploadImageRequest{
		Key:           presigned.Key,
		Caption:       caption,
		Tags:          tags,
		TaggedUserIDs: taggedUserIDs,
	})
	require.Nil(t, err)

	req, err := http.NewRequest(http.MethodPost, baseURL+"/api/images/_confirm", bytes.NewReader(bodyJSON))
	require.Nil(t, err)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", bearerToken(token))

	res, err := http.DefaultClient.Do(req)
	require.Nil(t, err)
	defer requireNil(t, res.Body.Close)
	require.Equal(t, http.StatusOK, res.StatusCode)

	respBody := &response.WebResponse[dto.ImageResponse]{}
	require.Nil(t, json.NewDecoder(res.Body).Decode(respBody))
	require.NotZero(t, respBody.Data.ID)
	return respBody.Data.ID
}

func updateImageTags(t *testing.T, token string, imageID int64, caption string, tags dto.ImageTagInputList, taggedUserIDs []int64) {
	t.Helper()

	bodyJSON, err := json.Marshal(dto.UpdateImageRequest{
		ID:            imageID,
		Caption:       caption,
		Tags:          tags,
		TaggedUserIDs: taggedUserIDs,
	})
	require.Nil(t, err)

	req, err := http.NewRequest(http.MethodPatch, fmt.Sprintf("%s/api/images/%d", baseURL, imageID), bytes.NewReader(bodyJSON))
	require.Nil(t, err)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", bearerToken(token))

	res, err := http.DefaultClient.Do(req)
	require.Nil(t, err)
	defer requireNil(t, res.Body.Close)
	require.Equal(t, http.StatusOK, res.StatusCode)
}

func getImage(t *testing.T, token string, imageID int64) dto.ImageResponse {
	t.Helper()

	req, err := http.NewRequest(http.MethodGet, fmt.Sprintf("%s/api/images/%d", baseURL, imageID), nil)
	require.Nil(t, err)
	req.Header.Set("Authorization", bearerToken(token))

	res, err := http.DefaultClient.Do(req)
	require.Nil(t, err)
	defer requireNil(t, res.Body.Close)
	require.Equal(t, http.StatusOK, res.StatusCode)

	respBody := &response.WebResponse[dto.ImageResponse]{}
	require.Nil(t, json.NewDecoder(res.Body).Decode(respBody))
	return respBody.Data
}

func getUserTaggedImages(t *testing.T, token string, userID int64) dto.TaggedImagesResponse {
	t.Helper()

	req, err := http.NewRequest(http.MethodGet, fmt.Sprintf("%s/api/users/%d/tagged?limit=50", baseURL, userID), nil)
	require.Nil(t, err)
	req.Header.Set("Authorization", bearerToken(token))

	res, err := http.DefaultClient.Do(req)
	require.Nil(t, err)
	defer requireNil(t, res.Body.Close)
	require.Equal(t, http.StatusOK, res.StatusCode)

	respBody := &response.WebResponse[dto.TaggedImagesResponse]{}
	require.Nil(t, json.NewDecoder(res.Body).Decode(respBody))
	return respBody.Data
}

func tagNotificationsOf(notifications dto.NotificationsResponse) []dto.NotificationResponse {
	var tags []dto.NotificationResponse
	for _, notification := range notifications.Data {
		if notification.Type == entity.NotificationTypeTag {
			tags = append(tags, notification)
		}
	}
	return tags
}

func waitForTagCount(t *testing.T, token string, want int) []dto.NotificationResponse {
	t.Helper()

	deadline := time.Now().Add(15 * time.Second)
	for {
		tags := tagNotificationsOf(listNotifications(t, token, 50))
		if len(tags) == want {
			return tags
		}
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %d tag notifications, got %d", want, len(tags))
		}
		time.Sleep(200 * time.Millisecond)
	}
}

// TestImageTags covers tagging users in a photo: both request shapes, stored
// coordinates, unknown users ignored, tagged_users on the image, the tagged
// photos page, re-sync on edit, notifications, and cleanup on delete.
func TestImageTags(t *testing.T) {
	ClearAll()

	aliceToken := registerAndLoginUser(t, "tag_alice", "password1234", "Tag Alice")
	bobToken := registerAndLoginUser(t, "tag_bob", "password1234", "Tag Bob")
	carolToken := registerAndLoginUser(t, "tag_carol", "password1234", "Tag Carol")

	aliceID := getUserID(t, "tag_alice")
	bobID := getUserID(t, "tag_bob")
	carolID := getUserID(t, "tag_carol")

	x, y := 0.25, 0.75
	imageID := uploadImageWithTags(t, aliceToken, "tagged photo",
		dto.ImageTagInputList{{UserID: bobID, X: &x, Y: &y}},
		[]int64{bobID, 999999}, // unknown user must be dropped
	)

	image := getImage(t, aliceToken, imageID)
	require.Len(t, image.TaggedUsers, 1)
	require.Equal(t, bobID, image.TaggedUsers[0].UserID)
	require.Equal(t, "tag_bob", image.TaggedUsers[0].Username)
	require.Equal(t, &x, image.TaggedUsers[0].X)
	require.Equal(t, &y, image.TaggedUsers[0].Y)

	// The tagged user's grid contains the photo; an untagged user's does not.
	require.Len(t, getUserTaggedImages(t, bobToken, bobID).Data, 1)
	require.Empty(t, getUserTaggedImages(t, carolToken, carolID).Data)

	// Bob is notified by the owner.
	tags := waitForTagCount(t, bobToken, 1)
	require.Equal(t, aliceID, tags[0].ActorID)
	require.Equal(t, imageID, tags[0].ImageID)
	require.Equal(t, "Tag Alice", tags[0].ActorName)

	// Swapping the tag set drops Bob and adds Carol.
	updateImageTags(t, aliceToken, imageID, "tagged photo edited",
		dto.ImageTagInputList{{UserID: carolID}}, nil)

	image = getImage(t, aliceToken, imageID)
	require.Len(t, image.TaggedUsers, 1)
	require.Equal(t, carolID, image.TaggedUsers[0].UserID)
	require.Nil(t, image.TaggedUsers[0].X)

	waitForTagCount(t, bobToken, 0)
	waitForTagCount(t, carolToken, 1)
	require.Empty(t, getUserTaggedImages(t, bobToken, bobID).Data)
	require.Len(t, getUserTaggedImages(t, carolToken, carolID).Data, 1)

	// Deleting the image removes it from the tagged page and clears tag
	// notifications.
	deleteImage(t, aliceToken, imageID)
	require.Empty(t, getUserTaggedImages(t, carolToken, carolID).Data)
	waitForTagCount(t, carolToken, 0)
}
