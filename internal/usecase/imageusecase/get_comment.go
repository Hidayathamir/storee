package imageusecase

import (
	"context"
	"net/http"
	"time"

	"github.com/Hidayathamir/storee/internal/converter"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/ctx/ctxuserauth"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/validatorkit"
	"gorm.io/gorm"
)

// enrichCommentLikes fills like_count + liked for every top-level comment and
// reply in res, for currentUser (nil means no liked flag can match).
func (u *ImageUsecaseImpl) enrichCommentLikes(ctx context.Context, db *gorm.DB, currentUser *dto.UserAuth, res *dto.CommentResponseList) error {
	commentIDs := []int64{}
	for _, comment := range *res {
		commentIDs = append(commentIDs, comment.ID)
		for _, reply := range comment.Replies {
			commentIDs = append(commentIDs, reply.ID)
		}
	}
	if len(commentIDs) == 0 {
		return nil
	}

	// No like repository wired (e.g. unit tests): comments carry no like data.
	if u.CommentLikeRepository == nil {
		return nil
	}

	counts, err := u.CommentLikeRepository.CountByCommentIDs(ctx, db, commentIDs)
	if err != nil {
		return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).enrichCommentLikes")
	}

	liked := map[int64]struct{}{}
	if currentUser != nil {
		liked, err = u.CommentLikeRepository.FindLikedCommentIDs(ctx, db, currentUser.ID, commentIDs)
		if err != nil {
			return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).enrichCommentLikes")
		}
	}

	for i := range *res {
		id := (*res)[i].ID
		(*res)[i].LikeCount = int(counts[id])
		_, (*res)[i].Liked = liked[id]
		for j := range (*res)[i].Replies {
			replyID := (*res)[i].Replies[j].ID
			(*res)[i].Replies[j].LikeCount = int(counts[replyID])
			_, (*res)[i].Replies[j].Liked = liked[replyID]
		}
	}

	return nil
}

func (u *ImageUsecaseImpl) GetComment(ctx context.Context, req dto.GetCommentRequest) (dto.CommentsResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.CommentsResponse{}, errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).GetComment")
	}

	cursor, hasCursor, err := req.Page.DecodeCursor()
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.CommentsResponse{}, errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).GetComment")
	}

	var cursorCreatedAt time.Time
	var cursorID int64
	if hasCursor {
		cursorCreatedAt = cursor.CreatedAt
		cursorID = cursor.ID
	}

	limit := req.Page.NormalizedLimit()

	// fetch one extra row to know whether a further page exists.
	commentList := entity.CommentList{}
	err = u.CommentRepository.FindTopLevelByImageID(ctx, u.DB, &commentList, req.ImageID, cursorCreatedAt, cursorID, limit+1)
	if err != nil {
		return dto.CommentsResponse{}, errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).GetComment")
	}

	hasMore := len(commentList) > limit
	if hasMore {
		commentList = commentList[:limit]
	}

	res := dto.CommentResponseList{}
	converter.EntityCommentListToDtoCommentResponseList(commentList, &res)

	if len(commentList) > 0 {
		parentIDs := make([]int64, 0, len(commentList))
		indexByParentID := make(map[int64]int, len(commentList))
		for i, comment := range commentList {
			parentIDs = append(parentIDs, comment.ID)
			indexByParentID[comment.ID] = i
		}

		replyList := entity.CommentList{}
		err = u.CommentRepository.FindRepliesByParentIDs(ctx, u.DB, &replyList, parentIDs)
		if err != nil {
			return dto.CommentsResponse{}, errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).GetComment")
		}

		for _, reply := range replyList {
			if reply.ParentCommentID == nil {
				continue
			}
			i, ok := indexByParentID[*reply.ParentCommentID]
			if !ok {
				continue
			}
			r := dto.CommentReplyResponse{}
			converter.EntityCommentToDtoCommentReplyResponse(reply, &r)
			res[i].Replies = append(res[i].Replies, r)
		}
	}

	err = u.enrichCommentLikes(ctx, u.DB, ctxuserauth.Get(ctx), &res)
	if err != nil {
		return dto.CommentsResponse{}, errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).GetComment")
	}

	var lastCreatedAt time.Time
	var lastID int64
	if len(commentList) > 0 {
		last := commentList[len(commentList)-1]
		lastCreatedAt = last.CreatedAt
		lastID = last.ID
	}

	return dto.PageFrom(res, hasMore, lastCreatedAt, lastID), nil
}
