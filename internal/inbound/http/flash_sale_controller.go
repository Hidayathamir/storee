package http

import (
	"net/http"
	"strconv"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/inbound/http/response"
	"github.com/Hidayathamir/storee/internal/usecase/flashsaleusecase"
	"github.com/Hidayathamir/storee/pkg/ctx/ctxuserauth"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/telemetry"
	"github.com/gofiber/fiber/v2"
)

type FlashSaleController struct {
	Cfg     *config.Config
	Usecase flashsaleusecase.FlashSaleUsecase
}

func NewFlashSaleController(cfg *config.Config, usecase flashsaleusecase.FlashSaleUsecase) *FlashSaleController {
	return &FlashSaleController{
		Cfg:     cfg,
		Usecase: usecase,
	}
}

// Create godoc
//
//	@Summary		Create flash sale
//	@Description	Create a time-boxed sale with per-variant flash price and stock
//	@Tags			flash-sales
//	@Security		SimpleApiKeyAuth
//	@Param			request	body		dto.CreateFlashSaleRequest	true	"Create Flash Sale Request"
//	@Success		200		{object}	response.WebResponse[dto.FlashSaleResponse]
//	@Router			/api/flash-sales [post]
func (c *FlashSaleController) Create(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	req := dto.CreateFlashSaleRequest{}
	err := ctx.BodyParser(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*FlashSaleController).Create")
	}

	req.Actor = ctxuserauth.Actor(ctx.UserContext())

	res, err := c.Usecase.Create(ctx.UserContext(), req)
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*FlashSaleController).Create")
	}

	return response.Data(ctx, http.StatusOK, res)
}

// Update godoc
//
//	@Summary		Update flash sale
//	@Description	Move the name or window of a flash sale; variant links stay unchanged
//	@Tags			flash-sales
//	@Security		SimpleApiKeyAuth
//	@Param			id		path		int							true	"Flash Sale ID"
//	@Param			request	body		dto.UpdateFlashSaleRequest	true	"Update Flash Sale Request"
//	@Success		200		{object}	response.WebResponse[dto.FlashSaleResponse]
//	@Router			/api/flash-sales/{id} [put]
func (c *FlashSaleController) Update(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	id, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*FlashSaleController).Update")
	}

	req := dto.UpdateFlashSaleRequest{}
	err = ctx.BodyParser(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*FlashSaleController).Update")
	}
	req.ID = id
	req.Actor = ctxuserauth.Actor(ctx.UserContext())

	res, err := c.Usecase.Update(ctx.UserContext(), req)
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*FlashSaleController).Update")
	}

	return response.Data(ctx, http.StatusOK, res)
}

// Delete godoc
//
//	@Summary		Delete flash sale
//	@Description	Soft-delete a flash sale and end its promo pricing at once
//	@Tags			flash-sales
//	@Security		SimpleApiKeyAuth
//	@Param			id	path		int	true	"Flash Sale ID"
//	@Success		200	{object}	response.WebResponse[string]
//	@Router			/api/flash-sales/{id} [delete]
func (c *FlashSaleController) Delete(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	id, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*FlashSaleController).Delete")
	}

	req := dto.DeleteFlashSaleRequest{ID: id, Actor: ctxuserauth.Actor(ctx.UserContext())}
	err = c.Usecase.Delete(ctx.UserContext(), req)
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*FlashSaleController).Delete")
	}

	return response.Data(ctx, http.StatusOK, "ok")
}

// GetByID godoc
//
//	@Summary		Get flash sale
//	@Description	Get one flash sale with its variant links
//	@Tags			flash-sales
//	@Security		SimpleApiKeyAuth
//	@Param			id	path		int	true	"Flash Sale ID"
//	@Success		200	{object}	response.WebResponse[dto.FlashSaleResponse]
//	@Router			/api/flash-sales/{id} [get]
func (c *FlashSaleController) GetByID(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	id, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*FlashSaleController).GetByID")
	}

	res, err := c.Usecase.GetByID(ctx.UserContext(), dto.GetFlashSaleRequest{ID: id})
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*FlashSaleController).GetByID")
	}

	return response.Data(ctx, http.StatusOK, res)
}

// List godoc
//
//	@Summary		List flash sales
//	@Description	List flash sales with cursor pagination
//	@Tags			flash-sales
//	@Security		SimpleApiKeyAuth
//	@Param			seller_id	query		int		false	"Seller ID filter"
//	@Param			cursor		query		string	false	"Cursor from previous page"
//	@Param			limit		query		int		false	"Page size (default 20, max 100)"
//	@Success		200			{object}	response.WebResponse[dto.ListFlashSalesResponse]
//	@Router			/api/flash-sales [get]
func (c *FlashSaleController) List(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	req := dto.ListFlashSalesRequest{Cursor: ctx.Query("cursor")}
	if raw := ctx.Query("limit"); raw != "" {
		limit, err := strconv.Atoi(raw)
		if err != nil {
			err = errkit.SetCode(err, http.StatusBadRequest)
			logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
			return errkit.AddFuncName(err, "http.(*FlashSaleController).List")
		}
		req.Limit = limit
	}

	sellerID, err := queryInt64(ctx, "seller_id")
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*FlashSaleController).List")
	}
	req.SellerID = sellerID

	res, err := c.Usecase.List(ctx.UserContext(), req)
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*FlashSaleController).List")
	}

	return response.Data(ctx, http.StatusOK, res)
}
