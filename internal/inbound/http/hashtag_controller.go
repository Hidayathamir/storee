package http

import (
	"net/http"
	"strconv"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/inbound/http/response"
	"github.com/Hidayathamir/storee/internal/usecase/hashtagusecase"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/telemetry"
	"github.com/gofiber/fiber/v2"
)

type HashtagController struct {
	Cfg     *config.Config
	Usecase hashtagusecase.HashtagUsecase
}

func NewHashtagController(cfg *config.Config, usecase hashtagusecase.HashtagUsecase) *HashtagController {
	return &HashtagController{
		Cfg:     cfg,
		Usecase: usecase,
	}
}

// GetImages godoc
//
//	@Summary		Get images by hashtag
//	@Description	Images whose captions carry the hashtag, newest first (cursor paginated). An unknown tag is a 404.
//	@Tags			hashtags
//	@Produce		json
//	@Param			tag		path	string	true	"Hashtag body, without the leading #"
//	@Param			limit	query	int		false	"Page size (default 20, max 100)"
//	@Param			cursor	query	string	false	"Opaque cursor from the previous page; empty for the first page"
//	@Security		SimpleApiKeyAuth
//	@Success		200	{object}	response.WebResponse[dto.HashtagImagesResponse]
//	@Router			/api/hashtags/{tag}/images [get]
func (c *HashtagController) GetImages(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	req := dto.HashtagImagesRequest{
		Tag: ctx.Params("tag"),
	}
	if limitStr := ctx.Query("limit"); limitStr != "" {
		limit, err := strconv.Atoi(limitStr)
		if err != nil {
			err = errkit.SetCode(err, http.StatusBadRequest)
			logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
			return errkit.AddFuncName(err, "http.(*HashtagController).GetImages")
		}
		req.Page.Limit = limit
	}
	req.Page.Cursor = ctx.Query("cursor")

	res, err := c.Usecase.GetImagesByTag(ctx.UserContext(), req)
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*HashtagController).GetImages")
	}

	return response.Data(ctx, http.StatusOK, res)
}
