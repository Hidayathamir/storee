package http

import (
	"net/http"
	"strconv"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/inbound/http/response"
	"github.com/Hidayathamir/storee/internal/usecase/savedusecase"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/telemetry"
	"github.com/gofiber/fiber/v2"
)

type SavedController struct {
	Cfg     *config.Config
	Usecase savedusecase.SavedUsecase
}

func NewSavedController(cfg *config.Config, usecase savedusecase.SavedUsecase) *SavedController {
	return &SavedController{
		Cfg:     cfg,
		Usecase: usecase,
	}
}

// Save godoc
//
//	@Summary		Save image
//	@Description	Save an image for the current user. Saving is idempotent.
//	@Tags			saved
//	@Accept			json
//	@Produce		json
//	@Param			request	body	dto.SaveImageRequest	true	"Save Image Request"
//	@Security		SimpleApiKeyAuth
//	@Success		200	{object}	response.WebResponse[string]
//	@Router			/api/images/_save [post]
func (c *SavedController) Save(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	req := dto.SaveImageRequest{}
	err := ctx.BodyParser(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*SavedController).Save")
	}

	err = c.Usecase.Save(ctx.UserContext(), req)
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*SavedController).Save")
	}

	return response.Data(ctx, http.StatusOK, "ok")
}

// Unsave godoc
//
//	@Summary		Remove saved image
//	@Description	Remove the current user's save for an image. Removing an unsaved image is a no-op.
//	@Tags			saved
//	@Produce		json
//	@Param			imageId	path	int	true	"Image ID"
//	@Security		SimpleApiKeyAuth
//	@Success		200	{object}	response.WebResponse[string]
//	@Router			/api/images/{imageId}/save [delete]
func (c *SavedController) Unsave(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	imageID, err := strconv.ParseInt(ctx.Params("imageId"), 10, 64)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*SavedController).Unsave")
	}

	req := dto.UnsaveImageRequest{
		ImageID: imageID,
	}

	err = c.Usecase.Unsave(ctx.UserContext(), req)
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*SavedController).Unsave")
	}

	return response.Data(ctx, http.StatusOK, "ok")
}

// List godoc
//
//	@Summary		List saved images
//	@Description	The current user's saved images, newest saved first (cursor paginated).
//	@Tags			saved
//	@Produce		json
//	@Param			limit	query	int		false	"Page size (default 20, max 100)"
//	@Param			cursor	query	string	false	"Opaque cursor from the previous page; empty for the first page"
//	@Security		SimpleApiKeyAuth
//	@Success		200	{object}	response.WebResponse[dto.SavedPostsResponse]
//	@Router			/api/saved [get]
func (c *SavedController) List(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	req := dto.SavedPostsRequest{}
	if limitStr := ctx.Query("limit"); limitStr != "" {
		limit, err := strconv.Atoi(limitStr)
		if err != nil {
			err = errkit.SetCode(err, http.StatusBadRequest)
			logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
			return errkit.AddFuncName(err, "http.(*SavedController).List")
		}
		req.Page.Limit = limit
	}
	req.Page.Cursor = ctx.Query("cursor")

	res, err := c.Usecase.List(ctx.UserContext(), req)
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*SavedController).List")
	}

	return response.Data(ctx, http.StatusOK, res)
}
