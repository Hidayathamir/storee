package http

import (
	"net/http"
	"strconv"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/inbound/http/response"
	"github.com/Hidayathamir/storee/internal/usecase/returnphotousecase"
	"github.com/Hidayathamir/storee/pkg/ctx/ctxuserauth"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/telemetry"
	"github.com/gofiber/fiber/v2"
)

type ReturnPhotoController struct {
	Config  *config.Config
	Usecase returnphotousecase.ReturnPhotoUsecase
}

func NewReturnPhotoController(cfg *config.Config, usecase returnphotousecase.ReturnPhotoUsecase) *ReturnPhotoController {
	return &ReturnPhotoController{Config: cfg, Usecase: usecase}
}

// Add godoc
//
//	@Summary		Add a photo to a return
//	@Description	The buyer adds a JPEG, PNG, WebP or GIF photo of up to 10 MB, at most 5 for one return
//	@Tags			shipments
//	@Security		SimpleApiKeyAuth
//	@Accept			mpfd
//	@Param			id		path		int		true	"Order ID"
//	@Param			file	formData	file	true	"Photo"
//	@Success		200		{object}	response.WebResponse[dto.AddReturnPhotoResponse]
//	@Router			/api/orders/{id}/return/photos [post]
func (c *ReturnPhotoController) Add(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	orderID, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*ReturnPhotoController).Add")
	}
	data, err := readFormFile(ctx)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*ReturnPhotoController).Add")
	}

	req := dto.AddReturnPhotoRequest{OrderID: orderID, UserID: ctxuserauth.Get(ctx.UserContext()).ID, Data: data}
	res, err := c.Usecase.Add(ctx.UserContext(), req)
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*ReturnPhotoController).Add")
	}

	return response.Data(ctx, http.StatusOK, res)
}

// Get godoc
//
//	@Summary		Get a photo of a return
//	@Description	Only for the buyer, the seller of the order, and an admin
//	@Tags			shipments
//	@Security		SimpleApiKeyAuth
//	@Produce		octet-stream
//	@Param			id		path	int	true	"Order ID"
//	@Param			photoId	path	int	true	"Photo ID"
//	@Success		200		{file}	file
//	@Router			/api/orders/{id}/return/photos/{photoId} [get]
func (c *ReturnPhotoController) Get(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	orderID, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*ReturnPhotoController).Get")
	}
	id, err := strconv.ParseInt(ctx.Params("photoId"), 10, 64)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*ReturnPhotoController).Get")
	}

	res, err := c.Usecase.Get(ctx.UserContext(), dto.GetReturnPhotoRequest{Actor: ctxuserauth.Actor(ctx.UserContext()), OrderID: orderID, ID: id})
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*ReturnPhotoController).Get")
	}

	return sendPhoto(ctx, dto.ChatPhotoResponse(res))
}
