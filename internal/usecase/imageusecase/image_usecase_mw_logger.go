package imageusecase

import (
	"context"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/telemetry"
	"github.com/sirupsen/logrus"
)

var _ ImageUsecase = &ImageUsecaseMwLogger{}

type ImageUsecaseMwLogger struct {
	Next ImageUsecase
}

func NewImageUsecaseMwLogger(next ImageUsecase) *ImageUsecaseMwLogger {
	return &ImageUsecaseMwLogger{
		Next: next,
	}
}

func (u *ImageUsecaseMwLogger) Comment(ctx context.Context, req dto.CommentImageRequest) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := u.Next.Comment(ctx, req)
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"req": req,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (u *ImageUsecaseMwLogger) LikeComment(ctx context.Context, req dto.LikeCommentRequest) (dto.CommentLikeResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.LikeComment(ctx, req)
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"req": req,
		"res": res,
	}
	logkit.LogMw(ctx, fields, err)

	return res, err
}

func (u *ImageUsecaseMwLogger) UnlikeComment(ctx context.Context, req dto.UnlikeCommentRequest) (dto.CommentLikeResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.UnlikeComment(ctx, req)
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"req": req,
		"res": res,
	}
	logkit.LogMw(ctx, fields, err)

	return res, err
}

func (u *ImageUsecaseMwLogger) Like(ctx context.Context, req dto.LikeImageRequest) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := u.Next.Like(ctx, req)
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"req": req,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (u *ImageUsecaseMwLogger) PresignUpload(ctx context.Context, req dto.PresignUploadImageRequest) (dto.PresignUploadImageResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.PresignUpload(ctx, req)
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"req": req,
		"res": res,
	}
	logkit.LogMw(ctx, fields, err)

	return res, err
}

func (u *ImageUsecaseMwLogger) ConfirmUpload(ctx context.Context, req dto.ConfirmUploadImageRequest) (dto.ImageResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.ConfirmUpload(ctx, req)
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"req": req,
		"res": res,
	}
	logkit.LogMw(ctx, fields, err)

	return res, err
}

func (u *ImageUsecaseMwLogger) GetImage(ctx context.Context, req dto.GetImageRequest) (dto.ImageResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.GetImage(ctx, req)
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"req": req,
		"res": res,
	}
	logkit.LogMw(ctx, fields, err)

	return res, err
}

func (u *ImageUsecaseMwLogger) GetFeed(ctx context.Context, req dto.FeedRequest) (dto.FeedResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.GetFeed(ctx, req)
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"req": req,
		"res": res,
	}
	logkit.LogMw(ctx, fields, err)

	return res, err
}

func (u *ImageUsecaseMwLogger) GetUserImages(ctx context.Context, req dto.UserImagesRequest) (dto.UserImagesResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.GetUserImages(ctx, req)
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"req": req,
		"res": res,
	}
	logkit.LogMw(ctx, fields, err)

	return res, err
}

func (u *ImageUsecaseMwLogger) GetTaggedImages(ctx context.Context, req dto.TaggedImagesRequest) (dto.TaggedImagesResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.GetTaggedImages(ctx, req)
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"req": req,
		"res": res,
	}
	logkit.LogMw(ctx, fields, err)

	return res, err
}

func (u *ImageUsecaseMwLogger) Explore(ctx context.Context, req dto.ExploreRequest) (dto.ExploreResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.Explore(ctx, req)
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"req": req,
		"res": res,
	}
	logkit.LogMw(ctx, fields, err)

	return res, err
}

func (u *ImageUsecaseMwLogger) SearchImages(ctx context.Context, req dto.SearchImagesRequest) (dto.SearchImagesResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.SearchImages(ctx, req)
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"req": req,
		"res": res,
	}
	logkit.LogMw(ctx, fields, err)

	return res, err
}

func (u *ImageUsecaseMwLogger) DeleteImage(ctx context.Context, req dto.DeleteImageRequest) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := u.Next.DeleteImage(ctx, req)
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"req": req,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (u *ImageUsecaseMwLogger) UpdateImage(ctx context.Context, req dto.UpdateImageRequest) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := u.Next.UpdateImage(ctx, req)
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"req": req,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (u *ImageUsecaseMwLogger) Unlike(ctx context.Context, req dto.UnlikeImageRequest) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := u.Next.Unlike(ctx, req)
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"req": req,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (u *ImageUsecaseMwLogger) DeleteImageComment(ctx context.Context, req dto.DeleteImageCommentRequest) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := u.Next.DeleteImageComment(ctx, req)
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"req": req,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (u *ImageUsecaseMwLogger) UpdateImageComment(ctx context.Context, req dto.UpdateImageCommentRequest) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := u.Next.UpdateImageComment(ctx, req)
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"req": req,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (u *ImageUsecaseMwLogger) GetComment(ctx context.Context, req dto.GetCommentRequest) (dto.CommentsResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.GetComment(ctx, req)
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"req": req,
		"res": res,
	}
	logkit.LogMw(ctx, fields, err)

	return res, err
}

func (u *ImageUsecaseMwLogger) GetLike(ctx context.Context, req dto.GetLikeRequest) (dto.LikesResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.GetLike(ctx, req)
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"req": req,
		"res": res,
	}
	logkit.LogMw(ctx, fields, err)

	return res, err
}

func (u *ImageUsecaseMwLogger) NotifyFollowerOnUpload(ctx context.Context, req dto.NotifyFollowerOnUploadRequest) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := u.Next.NotifyFollowerOnUpload(ctx, req)
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"req": req,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (u *ImageUsecaseMwLogger) SyncImageToElasticsearch(ctx context.Context, req dto.SyncImageToElasticsearchRequest) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := u.Next.SyncImageToElasticsearch(ctx, req)
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"req": req,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (u *ImageUsecaseMwLogger) NotifyUserImageCommented(ctx context.Context, req dto.NotifyUserImageCommentedRequest) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := u.Next.NotifyUserImageCommented(ctx, req)
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"req": req,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (u *ImageUsecaseMwLogger) BatchUpdateImageCommentCount(ctx context.Context, req dto.BatchUpdateImageCommentCountRequest) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := u.Next.BatchUpdateImageCommentCount(ctx, req)
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"req": req,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (u *ImageUsecaseMwLogger) NotifyUserImageLiked(ctx context.Context, req dto.NotifyUserImageLikedRequest) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := u.Next.NotifyUserImageLiked(ctx, req)
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"req": req,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (u *ImageUsecaseMwLogger) BatchUpdateImageLikeCount(ctx context.Context, req dto.BatchUpdateImageLikeCountRequest) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := u.Next.BatchUpdateImageLikeCount(ctx, req)
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"req": req,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (u *ImageUsecaseMwLogger) CleanupDeletedImageStorage(ctx context.Context, req dto.CleanupDeletedImageStorageRequest) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := u.Next.CleanupDeletedImageStorage(ctx, req)
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"req": req,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (u *ImageUsecaseMwLogger) SyncMentions(ctx context.Context, req dto.SyncMentionsRequest) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := u.Next.SyncMentions(ctx, req)
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"req": req,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}
