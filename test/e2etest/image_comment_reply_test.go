package e2etest

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/internal/inbound/http/response"
	"github.com/stretchr/testify/require"
)

func createComment(t *testing.T, token string, imageID int64, text string) int64 {
	t.Helper()

	reqBody := dto.CommentImageRequest{
		ImageID: imageID,
		Comment: text,
	}
	bodyJson, err := json.Marshal(reqBody)
	require.Nil(t, err)

	req, err := http.NewRequest(http.MethodPost, baseURL+"/api/images/_comment", bytes.NewReader(bodyJson))
	require.Nil(t, err)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", bearerToken(token))

	res, err := http.DefaultClient.Do(req)
	require.Nil(t, err)
	defer requireNil(t, res.Body.Close)
	require.Equal(t, http.StatusOK, res.StatusCode)

	comment := entity.Comment{}
	err = db.Where("image_id = ? AND comment = ?", imageID, text).Order("id desc").First(&comment).Error
	require.Nil(t, err)
	return comment.ID
}

func createReply(t *testing.T, token string, imageID, parentID int64, text string) int64 {
	t.Helper()

	reqBody := dto.CommentImageRequest{
		ImageID:         imageID,
		Comment:         text,
		ParentCommentID: &parentID,
	}
	bodyJson, err := json.Marshal(reqBody)
	require.Nil(t, err)

	req, err := http.NewRequest(http.MethodPost, baseURL+"/api/images/_comment", bytes.NewReader(bodyJson))
	require.Nil(t, err)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", bearerToken(token))

	res, err := http.DefaultClient.Do(req)
	require.Nil(t, err)
	defer requireNil(t, res.Body.Close)
	require.Equal(t, http.StatusOK, res.StatusCode)

	comment := entity.Comment{}
	err = db.Where("parent_comment_id = ? AND comment = ?", parentID, text).First(&comment).Error
	require.Nil(t, err)
	return comment.ID
}

func getComments(t *testing.T, token string, imageID int64) dto.CommentsResponse {
	t.Helper()

	url := fmt.Sprintf("%s/api/images/%d/comments", baseURL, imageID)
	req, err := http.NewRequest(http.MethodGet, url, nil)
	require.Nil(t, err)
	req.Header.Set("Authorization", bearerToken(token))

	res, err := http.DefaultClient.Do(req)
	require.Nil(t, err)
	defer requireNil(t, res.Body.Close)
	require.Equal(t, http.StatusOK, res.StatusCode)

	respBody := &response.WebResponse[dto.CommentsResponse]{}
	require.Nil(t, json.NewDecoder(res.Body).Decode(respBody))
	return respBody.Data
}

func deleteComment(t *testing.T, token string, imageID, commentID int64) int {
	t.Helper()

	url := fmt.Sprintf("%s/api/images/%d/comments/%d", baseURL, imageID, commentID)
	req, err := http.NewRequest(http.MethodDelete, url, nil)
	require.Nil(t, err)
	req.Header.Set("Authorization", bearerToken(token))

	res, err := http.DefaultClient.Do(req)
	require.Nil(t, err)
	defer requireNil(t, res.Body.Close)
	return res.StatusCode
}

func TestCommentReply(t *testing.T) {
	ClearAll()

	token := registerAndLoginDefaultUser(t)
	imageID := uploadImage(t, token)

	parentID := createComment(t, token, imageID, "parent")

	// User B replies to the top-level comment.
	tokenB := registerAndLoginUser(t, "replier", "password1234", "Replier")
	replyID := createReply(t, tokenB, imageID, parentID, "a reply")

	// GET returns the top-level comment with its reply nested.
	page := getComments(t, token, imageID)
	require.Len(t, page.Data, 1)
	require.Equal(t, parentID, page.Data[0].ID)
	require.Len(t, page.Data[0].Replies, 1)
	require.Equal(t, replyID, page.Data[0].Replies[0].ID)
	require.Equal(t, parentID, *page.Data[0].Replies[0].ParentCommentID)

	// Replying to a reply is rejected (one level only).
	nested := dto.CommentImageRequest{
		ImageID:         imageID,
		Comment:         "nested",
		ParentCommentID: &replyID,
	}
	bodyJson, err := json.Marshal(nested)
	require.Nil(t, err)
	reqNested, err := http.NewRequest(http.MethodPost, baseURL+"/api/images/_comment", bytes.NewReader(bodyJson))
	require.Nil(t, err)
	reqNested.Header.Set("Content-Type", "application/json")
	reqNested.Header.Set("Authorization", bearerToken(tokenB))
	resNested, err := http.DefaultClient.Do(reqNested)
	require.Nil(t, err)
	require.Nil(t, resNested.Body.Close())
	require.Equal(t, http.StatusBadRequest, resNested.StatusCode)
}

func TestDeleteParentCommentRemovesReplies(t *testing.T) {
	ClearAll()

	token := registerAndLoginDefaultUser(t)
	imageID := uploadImage(t, token)

	parentID := createComment(t, token, imageID, "parent")
	createReply(t, token, imageID, parentID, "reply")

	require.Equal(t, http.StatusOK, deleteComment(t, token, imageID, parentID))

	page := getComments(t, token, imageID)
	require.Empty(t, page.Data)

	var replyCount int64
	err := db.Model(&entity.Comment{}).Where("parent_comment_id = ?", parentID).Count(&replyCount).Error
	require.Nil(t, err)
	require.Equal(t, int64(0), replyCount)
}

func TestDeleteReplyOnly(t *testing.T) {
	ClearAll()

	token := registerAndLoginDefaultUser(t)
	imageID := uploadImage(t, token)

	parentID := createComment(t, token, imageID, "parent")
	replyID := createReply(t, token, imageID, parentID, "reply")

	require.Equal(t, http.StatusOK, deleteComment(t, token, imageID, replyID))

	page := getComments(t, token, imageID)
	require.Len(t, page.Data, 1)
	require.Equal(t, parentID, page.Data[0].ID)
	require.Empty(t, page.Data[0].Replies)
}
