package e2etest

import (
	"fmt"
	"net/http"
	"testing"

	"encoding/json"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/internal/inbound/http/response"
	"github.com/stretchr/testify/require"
)

func commentLikeURL(imageID, commentID int64) string {
	return fmt.Sprintf("%s/api/images/%d/comments/%d/like", baseURL, imageID, commentID)
}

func likeComment(t *testing.T, token string, imageID, commentID int64) (int, dto.CommentLikeResponse) {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, commentLikeURL(imageID, commentID), nil)
	require.Nil(t, err)
	req.Header.Set("Authorization", bearerToken(token))
	res, err := http.DefaultClient.Do(req)
	require.Nil(t, err)
	defer requireNil(t, res.Body.Close)
	respBody := &response.WebResponse[dto.CommentLikeResponse]{}
	_ = json.NewDecoder(res.Body).Decode(respBody)
	return res.StatusCode, respBody.Data
}

func unlikeComment(t *testing.T, token string, imageID, commentID int64) (int, dto.CommentLikeResponse) {
	t.Helper()
	req, err := http.NewRequest(http.MethodDelete, commentLikeURL(imageID, commentID), nil)
	require.Nil(t, err)
	req.Header.Set("Authorization", bearerToken(token))
	res, err := http.DefaultClient.Do(req)
	require.Nil(t, err)
	defer requireNil(t, res.Body.Close)
	respBody := &response.WebResponse[dto.CommentLikeResponse]{}
	_ = json.NewDecoder(res.Body).Decode(respBody)
	return res.StatusCode, respBody.Data
}

func imageLikeCount(t *testing.T, imageID int64) int {
	t.Helper()
	image := entity.Image{}
	require.Nil(t, db.First(&image, imageID).Error)
	return image.LikeCount
}

func commentLikeRowCount(t *testing.T, commentID int64) int64 {
	t.Helper()
	var n int64
	require.Nil(t, db.Table("comment_likes").Where("comment_id = ?", commentID).Count(&n).Error)
	return n
}

func TestCommentLike(t *testing.T) {
	ClearAll()

	tokenA := registerAndLoginDefaultUser(t)
	imageID := uploadImage(t, tokenA)
	tokenB := registerAndLoginUser(t, "comment-liker", "password1234", "Comment Liker")

	parentID := createComment(t, tokenA, imageID, "parent")
	replyID := createReply(t, tokenB, imageID, parentID, "a reply")

	imageLikesBefore := imageLikeCount(t, imageID)

	// Like a top-level comment.
	code, res := likeComment(t, tokenB, imageID, parentID)
	require.Equal(t, http.StatusOK, code)
	require.Equal(t, 1, res.LikeCount)
	require.True(t, res.Liked)

	// Liking is idempotent: a second like doesn't double-count.
	code, res = likeComment(t, tokenB, imageID, parentID)
	require.Equal(t, http.StatusOK, code)
	require.Equal(t, 1, res.LikeCount)
	require.True(t, res.Liked)
	require.Equal(t, int64(1), commentLikeRowCount(t, parentID))

	// Like a reply.
	code, res = likeComment(t, tokenA, imageID, replyID)
	require.Equal(t, http.StatusOK, code)
	require.Equal(t, 1, res.LikeCount)
	require.True(t, res.Liked)

	// Comments and replies report like_count + liked for the current user.
	page := getComments(t, tokenB, imageID)
	require.Len(t, page.Data, 1)
	require.Equal(t, 1, page.Data[0].LikeCount)
	require.True(t, page.Data[0].Liked)
	require.Len(t, page.Data[0].Replies, 1)
	require.Equal(t, 1, page.Data[0].Replies[0].LikeCount)
	require.False(t, page.Data[0].Replies[0].Liked) // tokenB didn't like the reply

	// liked is per current user.
	pageA := getComments(t, tokenA, imageID)
	require.False(t, pageA.Data[0].Liked)
	require.True(t, pageA.Data[0].Replies[0].Liked)

	// Comment likes don't touch image like count.
	require.Equal(t, imageLikesBefore, imageLikeCount(t, imageID))

	// Unlike removes it; unliking again is a no-op.
	code, res = unlikeComment(t, tokenB, imageID, parentID)
	require.Equal(t, http.StatusOK, code)
	require.Equal(t, 0, res.LikeCount)
	require.False(t, res.Liked)

	code, res = unlikeComment(t, tokenB, imageID, parentID)
	require.Equal(t, http.StatusOK, code)
	require.Equal(t, 0, res.LikeCount)
	require.False(t, res.Liked)
	require.Equal(t, int64(0), commentLikeRowCount(t, parentID))
	require.Equal(t, imageLikesBefore, imageLikeCount(t, imageID))
}

func TestCommentLikeValidation(t *testing.T) {
	ClearAll()

	tokenA := registerAndLoginDefaultUser(t)
	imageID := uploadImage(t, tokenA)
	otherImageID := uploadImage(t, tokenA)
	tokenB := registerAndLoginUser(t, "validator", "password1234", "Validator")

	commentID := createComment(t, tokenA, imageID, "hello")

	// Comment doesn't exist.
	code, _ := likeComment(t, tokenB, imageID, 999999)
	require.Equal(t, http.StatusNotFound, code)

	// Comment belongs to a different image.
	code, _ = likeComment(t, tokenB, otherImageID, commentID)
	require.Equal(t, http.StatusNotFound, code)
	code, _ = unlikeComment(t, tokenB, otherImageID, commentID)
	require.Equal(t, http.StatusNotFound, code)

	// Unknown image in path.
	code, _ = likeComment(t, tokenB, 999999, commentID)
	require.Equal(t, http.StatusNotFound, code)

	// Deleted comment can't be liked or unliked.
	require.Equal(t, http.StatusOK, deleteComment(t, tokenA, imageID, commentID))
	code, _ = likeComment(t, tokenB, imageID, commentID)
	require.Equal(t, http.StatusNotFound, code)
	code, _ = unlikeComment(t, tokenB, imageID, commentID)
	require.Equal(t, http.StatusNotFound, code)

	// Unauthenticated requests are rejected.
	req, err := http.NewRequest(http.MethodPost, commentLikeURL(imageID, commentID), nil)
	require.Nil(t, err)
	res, err := http.DefaultClient.Do(req)
	require.Nil(t, err)
	defer requireNil(t, res.Body.Close)
	require.Equal(t, http.StatusUnauthorized, res.StatusCode)
}
