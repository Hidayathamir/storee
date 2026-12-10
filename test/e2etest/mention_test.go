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
	"github.com/stretchr/testify/require"
)

// mentionsOf filters a notification page down to @mention notifications.
func mentionsOf(notifications dto.NotificationsResponse) []dto.NotificationResponse {
	var mentions []dto.NotificationResponse
	for _, notification := range notifications.Data {
		if notification.Type == entity.NotificationTypeMention {
			mentions = append(mentions, notification)
		}
	}
	return mentions
}

// waitForMentionCount polls until the user has exactly want mention
// notifications, then returns them.
func waitForMentionCount(t *testing.T, token string, want int) []dto.NotificationResponse {
	t.Helper()

	deadline := time.Now().Add(15 * time.Second)
	for {
		mentions := mentionsOf(listNotifications(t, token, 50))
		if len(mentions) == want {
			return mentions
		}
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %d mention notifications, got %d", want, len(mentions))
		}
		time.Sleep(200 * time.Millisecond)
	}
}

func updateImageCaption(t *testing.T, token string, imageID int64, caption string) {
	t.Helper()

	bodyJSON, err := json.Marshal(dto.UpdateImageRequest{ID: imageID, Caption: caption})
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

func updateComment(t *testing.T, token string, imageID, commentID int64, text string) {
	t.Helper()

	bodyJSON, err := json.Marshal(dto.UpdateImageCommentRequest{Comment: text})
	require.Nil(t, err)

	req, err := http.NewRequest(http.MethodPatch, fmt.Sprintf("%s/api/images/%d/comments/%d", baseURL, imageID, commentID), bytes.NewReader(bodyJSON))
	require.Nil(t, err)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", bearerToken(token))

	res, err := http.DefaultClient.Do(req)
	require.Nil(t, err)
	defer requireNil(t, res.Body.Close)
	require.Equal(t, http.StatusOK, res.StatusCode)
}

// TestCaptionMentions covers @mentions in an image caption: case-insensitive
// matching, unknown and self handles ignored, a single notification per target,
// and re-parsing when the caption is edited.
func TestCaptionMentions(t *testing.T) {
	ClearAll()

	aliceToken := registerAndLoginUser(t, "mention_alice", "password1234", "Mention Alice")
	bobToken := registerAndLoginUser(t, "mention_bob", "password1234", "Mention Bob")
	carolToken := registerAndLoginUser(t, "mention_carol", "password1234", "Mention Carol")

	aliceID := getUserID(t, "mention_alice")

	imageID := uploadImageWithCaption(t, aliceToken, "photo by @Mention_Bob and @mention_bob and @ghost and @mention_alice")

	mentions := waitForMentionCount(t, bobToken, 1)
	require.Equal(t, aliceID, mentions[0].ActorID)
	require.Equal(t, "Mention Alice", mentions[0].ActorName)
	require.Equal(t, imageID, mentions[0].ImageID)

	// Self mentions and unknown handles produce nothing.
	require.Empty(t, mentionsOf(listNotifications(t, aliceToken, 50)))

	// Editing the caption replaces the mention set: Bob loses his, Carol gains one.
	updateImageCaption(t, aliceToken, imageID, "photo by @mention_carol and @mention_alice")

	carolMentions := waitForMentionCount(t, carolToken, 1)
	require.Equal(t, aliceID, carolMentions[0].ActorID)
	waitForMentionCount(t, bobToken, 0)

	// Deleting the image clears its caption mentions.
	deleteImage(t, aliceToken, imageID)
	waitForMentionCount(t, carolToken, 0)
}

// TestCommentMentions covers @mentions in comments and replies, re-parsing on
// edit, and removal when the comment (or its parent) is deleted.
func TestCommentMentions(t *testing.T) {
	ClearAll()

	aliceToken := registerAndLoginUser(t, "mention_comment_alice", "password1234", "Comment Alice")
	bobToken := registerAndLoginUser(t, "mention_comment_bob", "password1234", "Comment Bob")
	carolToken := registerAndLoginUser(t, "mention_comment_carol", "password1234", "Comment Carol")

	bobID := getUserID(t, "mention_comment_bob")

	imageID := uploadImageWithCaption(t, aliceToken, "plain caption")

	commentID := createComment(t, bobToken, imageID, "hi @Mention_Comment_Alice @mention_comment_alice @mention_comment_bob @ghost")
	mentions := waitForMentionCount(t, aliceToken, 1)
	require.Equal(t, bobID, mentions[0].ActorID)
	require.Equal(t, imageID, mentions[0].ImageID)

	// The author is never notified about their own mention.
	require.Empty(t, mentionsOf(listNotifications(t, bobToken, 50)))

	// Re-parse on edit: Alice is dropped, Carol is added.
	updateComment(t, bobToken, imageID, commentID, "edited @mention_comment_carol")
	waitForMentionCount(t, aliceToken, 0)
	waitForMentionCount(t, carolToken, 1)

	// Deleting the comment clears its mentions.
	deleteComment(t, bobToken, imageID, commentID)
	waitForMentionCount(t, carolToken, 0)

	// Deleting a parent comment also clears mentions from its replies.
	parentID := createComment(t, bobToken, imageID, "parent @mention_comment_carol")
	waitForMentionCount(t, carolToken, 1)
	createReply(t, aliceToken, imageID, parentID, "reply @mention_comment_carol")
	waitForMentionCount(t, carolToken, 2)

	deleteComment(t, bobToken, imageID, parentID)
	waitForMentionCount(t, carolToken, 0)
}
