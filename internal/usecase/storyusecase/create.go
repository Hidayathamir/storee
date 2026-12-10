package storyusecase

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/Hidayathamir/storee/internal/converter"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/constant/s3key"
	"github.com/Hidayathamir/storee/pkg/ctx/ctxuserauth"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/validatorkit"
)

// storyTTL is how long a story stays visible; Instagram-style stories expire
// after a day.
const storyTTL = 24 * time.Hour

func (u *StoryUsecaseImpl) Create(ctx context.Context, req dto.CreateStoryRequest) (dto.StoryResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.StoryResponse{}, errkit.AddFuncName(err, "storyusecase.(*StoryUsecaseImpl).Create")
	}

	userAuth := ctxuserauth.Get(ctx)
	if userAuth == nil || userAuth.Username == "" {
		err := errors.New("unauthenticated")
		err = errkit.SetCode(err, http.StatusUnauthorized)
		return dto.StoryResponse{}, errkit.AddFuncName(err, "storyusecase.(*StoryUsecaseImpl).Create")
	}

	if !s3key.OwnedBy(req.Key, userAuth.Username) {
		err := errors.New("upload key does not belong to the authenticated user")
		err = errkit.SetCode(err, http.StatusForbidden)
		return dto.StoryResponse{}, errkit.AddFuncName(err, "storyusecase.(*StoryUsecaseImpl).Create")
	}

	exists, err := u.S3Client.ObjectExists(ctx, dto.S3ObjectExistsRequest(req))
	if err != nil {
		return dto.StoryResponse{}, errkit.AddFuncName(err, "storyusecase.(*StoryUsecaseImpl).Create")
	}
	if !exists.Exists {
		err = errkit.SetCode(errors.New("upload not found in storage"), http.StatusBadRequest)
		return dto.StoryResponse{}, errkit.AddFuncName(err, "storyusecase.(*StoryUsecaseImpl).Create")
	}
	if exists.Size > u.Cfg.GetImageMaxUploadBytes() {
		err := errors.New("uploaded object exceeds the maximum size")
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.StoryResponse{}, errkit.AddFuncName(err, "storyusecase.(*StoryUsecaseImpl).Create")
	}

	story := entity.Story{
		UserID:    userAuth.ID,
		ImageURL:  s3key.ImageURL(u.Cfg.GetAWSBaseEndpoint(), req.Key),
		ExpiresAt: time.Now().Add(storyTTL),
	}

	err = u.StoryRepository.Create(ctx, u.DB, &story)
	if err != nil {
		return dto.StoryResponse{}, errkit.AddFuncName(err, "storyusecase.(*StoryUsecaseImpl).Create")
	}

	res := dto.StoryResponse{}
	converter.EntityStoryToDtoStoryResponse(story, &res)
	// The author never gets a view row for their own story, so it is seen by
	// definition — otherwise their just-posted story would look unwatched.
	res.Seen = true

	return res, nil
}
