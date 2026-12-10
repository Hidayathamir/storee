package imageusecase

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/Hidayathamir/storee/internal/converter"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/constant/column"
	"github.com/Hidayathamir/storee/pkg/constant/s3key"
	"github.com/Hidayathamir/storee/pkg/ctx/ctxuserauth"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/validatorkit"
	"gorm.io/gorm"
)

const presignUploadExpiry = 15 * time.Minute

// Only raster formats are presigned. HTML and SVG are excluded on purpose: they
// execute script when served from the object origin.
var allowedUploadContentTypes = map[string]struct{}{
	"image/jpeg": {},
	"image/png":  {},
	"image/webp": {},
	"image/gif":  {},
}

func (u *ImageUsecaseImpl) PresignUpload(ctx context.Context, req dto.PresignUploadImageRequest) (dto.PresignUploadImageResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.PresignUploadImageResponse{}, errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).PresignUpload")
	}

	if _, ok := allowedUploadContentTypes[strings.ToLower(req.ContentType)]; !ok {
		err := errors.New("unsupported content type")
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.PresignUploadImageResponse{}, errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).PresignUpload")
	}

	// Reject an over-cap upload before a URL is minted. The declared size is
	// signed into the URL, and the object HEAD at confirm re-checks the real
	// size, so a client that under-declares gains nothing.
	if maxBytes := u.Cfg.GetImageMaxUploadBytes(); maxBytes > 0 && req.Size > maxBytes {
		err := errors.New("declared upload size exceeds the maximum")
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.PresignUploadImageResponse{}, errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).PresignUpload")
	}

	s3PresignReq := dto.S3PresignUploadRequest{ExpiresIn: presignUploadExpiry}
	converter.DtoPresignUploadImageRequestToDtoS3PresignUploadRequest(ctx, req, &s3PresignReq)

	presigned, err := u.S3Client.PresignUploadImage(ctx, s3PresignReq)
	if err != nil {
		return dto.PresignUploadImageResponse{}, errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).PresignUpload")
	}

	res := dto.PresignUploadImageResponse{
		UploadURL: presigned.UploadURL,
		Key:       presigned.Key,
		URL:       s3key.ImageURL(u.Cfg.GetAWSBaseEndpoint(), presigned.Key),
	}

	return res, nil
}

func (u *ImageUsecaseImpl) ConfirmUpload(ctx context.Context, req dto.ConfirmUploadImageRequest) (dto.ImageResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.ImageResponse{}, errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).ConfirmUpload")
	}

	userAuth := ctxuserauth.Get(ctx)
	if userAuth == nil || userAuth.Username == "" || !s3key.OwnedBy(req.Key, userAuth.Username) {
		err := errors.New("upload key does not belong to the authenticated user")
		err = errkit.SetCode(err, http.StatusForbidden)
		return dto.ImageResponse{}, errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).ConfirmUpload")
	}

	exists, err := u.S3Client.ObjectExists(ctx, dto.S3ObjectExistsRequest{Key: req.Key})
	if err != nil {
		return dto.ImageResponse{}, errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).ConfirmUpload")
	}
	if !exists.Exists {
		err = errkit.SetCode(errors.New("upload not found in storage"), http.StatusBadRequest)
		return dto.ImageResponse{}, errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).ConfirmUpload")
	}
	if exists.Size > u.Cfg.GetImageMaxUploadBytes() {
		err := errors.New("uploaded object exceeds the maximum size")
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.ImageResponse{}, errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).ConfirmUpload")
	}

	image := entity.Image{
		UserID:  userAuth.ID,
		Caption: req.Caption,
		URL:     s3key.ImageURL(u.Cfg.GetAWSBaseEndpoint(), req.Key),
	}

	tags := imageTagsFromRequest(req.TaggedUserIDs, req.Tags)
	taggedUserIDs := []int64{}

	err = u.DB.Transaction(func(tx *gorm.DB) error {
		err := u.ImageRepository.Create(ctx, tx, &image)
		if err != nil {
			return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).ConfirmUpload")
		}

		if len(tags) > 0 {
			taggedUserIDs, err = u.replaceImageTags(ctx, tx, image.ID, tags)
			if err != nil {
				return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).ConfirmUpload")
			}
		}

		syncReq := dto.SyncImageHashtagsRequest{ImageID: image.ID, Caption: image.Caption}
		err = u.HashtagUsecase.SyncImageHashtags(ctx, tx, syncReq)
		if err != nil {
			return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).ConfirmUpload")
		}

		event := dto.ImageUploadedEvent{}
		converter.EntityImageToDtoImageUploadedEvent(image, &event)

		err = u.ImageProducer.SendImageUploaded(ctx, tx, &event)
		if err != nil {
			return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).ConfirmUpload")
		}

		err = u.sendMentionSync(ctx, tx, entity.NotificationSourceImage, image.ID)
		if err != nil {
			return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).ConfirmUpload")
		}

		return nil
	})
	if err != nil {
		dupErr := err
		// A repeat confirm of the same object collides with the partial unique
		// index on images(url). The upload is already recorded, so answer with
		// that row instead of failing. The same branch absorbs the concurrent
		// double-confirm race: one transaction inserts, the other lands here.
		if errors.Is(dupErr, gorm.ErrDuplicatedKey) {
			return u.confirmedImageByURL(ctx, image.URL, dupErr)
		}
		return dto.ImageResponse{}, errkit.AddFuncName(dupErr, "imageusecase.(*ImageUsecaseImpl).ConfirmUpload")
	}

	if len(taggedUserIDs) > 0 {
		err = u.syncTagNotifications(ctx, image.ID, userAuth.ID, taggedUserIDs)
		if err != nil {
			return dto.ImageResponse{}, err
		}
	}

	res := dto.ImageResponse{}
	converter.EntityImageToDtoImageResponse(image, &res)

	return res, nil
}

// confirmedImageByURL returns the already-confirmed image for an object URL. If
// no live row carries the URL, the duplicate-key error came from something else,
// so the original error is propagated.
func (u *ImageUsecaseImpl) confirmedImageByURL(ctx context.Context, url string, cause error) (dto.ImageResponse, error) {
	// GORM's soft-delete scope keeps this to live rows, which is what the
	// partial unique index covers.
	existing := entity.Image{}
	err := u.DB.WithContext(ctx).Where(column.URL.Eq(url)).Take(&existing).Error
	if err != nil {
		return dto.ImageResponse{}, errkit.AddFuncName(cause, "imageusecase.(*ImageUsecaseImpl).confirmedImageByURL")
	}

	res := dto.ImageResponse{}
	converter.EntityImageToDtoImageResponse(existing, &res)

	return res, nil
}
