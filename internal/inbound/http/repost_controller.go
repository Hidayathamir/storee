package http

import (
	"net/http"
	"strconv"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/inbound/http/response"
	"github.com/Hidayathamir/storee/internal/usecase/repostusecase"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/telemetry"
	"github.com/gofiber/fiber/v2"
)

type RepostController struct {
	Cfg     *config.Config
	Usecase repostusecase.RepostUsecase
}

func NewRepostController(cfg *config.Config, usecase repostusecase.RepostUsecase) *RepostController {
	return &RepostController{
		Cfg:     cfg,
		Usecase: usecase,
	}
}

// Repost godoc
//
//	@Summary		Repost image
//	@Description	Share an image to the current user's profile. Reposting is idempotent; the original post is referenced, never copied.
//	@Tags			reposts
//	@Produce		json
//	@Param			imageId	path	int	true	"Image ID"
//	@Security		SimpleApiKeyAuth
//	@Success		200	{object}	response.WebResponse[string]
//	@Router			/api/images/{imageId}/_repost [post]
func (c *RepostController) Repost(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	imageID, err := strconv.ParseInt(ctx.Params("imageId"), 10, 64)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*RepostController).Repost")
	}

	req := dto.RepostImageRequest{
		ImageID: imageID,
	}

	err = c.Usecase.Repost(ctx.UserContext(), req)
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*RepostController).Repost")
	}

	return response.Data(ctx, http.StatusOK, "ok")
}

// Unrepost godoc
//
//	@Summary		Remove repost
//	@Description	Remove the current user's repost of an image. Removing a missing repost is a no-op.
//	@Tags			reposts
//	@Produce		json
//	@Param			imageId	path	int	true	"Image ID"
//	@Security		SimpleApiKeyAuth
//	@Success		200	{object}	response.WebResponse[string]
//	@Router			/api/images/{imageId}/_repost [delete]
func (c *RepostController) Unrepost(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	imageID, err := strconv.ParseInt(ctx.Params("imageId"), 10, 64)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*RepostController).Unrepost")
	}

	req := dto.UnrepostImageRequest{
		ImageID: imageID,
	}

	err = c.Usecase.Unrepost(ctx.UserContext(), req)
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*RepostController).Unrepost")
	}

	return response.Data(ctx, http.StatusOK, "ok")
}

// List godoc
//
//	@Summary		List user reposts
//	@Description	A user's reposts, newest first (cursor paginated). Each item is the original image plus reposted_by.
//	@Tags			reposts
//	@Produce		json
//	@Param			id		path	int		true	"User ID"
//	@Param			limit	query	int		false	"Page size (default 20, max 100)"
//	@Param			cursor	query	string	false	"Opaque cursor from the previous page; empty for the first page"
//	@Security		SimpleApiKeyAuth
//	@Success		200	{object}	response.WebResponse[dto.RepostsResponse]
//	@Router			/api/users/{id}/reposts [get]
func (c *RepostController) List(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	userID, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*RepostController).List")
	}

	req := dto.RepostsRequest{
		UserID: userID,
	}
	if limitStr := ctx.Query("limit"); limitStr != "" {
		limit, err := strconv.Atoi(limitStr)
		if err != nil {
			err = errkit.SetCode(err, http.StatusBadRequest)
			logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
			return errkit.AddFuncName(err, "http.(*RepostController).List")
		}
		req.Page.Limit = limit
	}
	req.Page.Cursor = ctx.Query("cursor")

	res, err := c.Usecase.List(ctx.UserContext(), req)
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*RepostController).List")
	}

	return response.Data(ctx, http.StatusOK, res)
}
