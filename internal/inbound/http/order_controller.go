package http

import (
	"net/http"
	"strconv"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/inbound/http/response"
	"github.com/Hidayathamir/storee/internal/usecase/orderusecase"
	"github.com/Hidayathamir/storee/pkg/ctx/ctxuserauth"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/telemetry"
	"github.com/gofiber/fiber/v2"
)

type OrderController struct {
	Cfg     *config.Config
	Usecase orderusecase.OrderUsecase
}

func NewOrderController(cfg *config.Config, usecase orderusecase.OrderUsecase) *OrderController {
	return &OrderController{
		Cfg:     cfg,
		Usecase: usecase,
	}
}

// Create godoc
//
//	@Summary		Create order from cart
//	@Description	Create a pending_payment order from the current user cart, snapshotting items and decrementing stock
//	@Tags			orders
//	@Security		SimpleApiKeyAuth
//	@Param			request	body		dto.CreateOrderRequest	true	"Create Order Request"
//	@Success		200		{object}	response.WebResponse[dto.OrderResponse]
//	@Router			/api/orders [post]
func (c *OrderController) Create(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	userAuth := ctxuserauth.Get(ctx.UserContext())

	req := dto.CreateOrderRequest{}
	err := ctx.BodyParser(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*OrderController).Create")
	}
	req.UserID = userAuth.ID

	res, err := c.Usecase.Create(ctx.UserContext(), req)
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*OrderController).Create")
	}

	return response.Data(ctx, http.StatusOK, res)
}

// GetByID godoc
//
//	@Summary		Get order
//	@Description	Get one order of the current user with its item snapshots
//	@Tags			orders
//	@Security		SimpleApiKeyAuth
//	@Param			id	path		int	true	"Order ID"
//	@Success		200	{object}	response.WebResponse[dto.OrderResponse]
//	@Router			/api/orders/{id} [get]
func (c *OrderController) GetByID(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	userAuth := ctxuserauth.Get(ctx.UserContext())

	id, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*OrderController).GetByID")
	}

	res, err := c.Usecase.GetByID(ctx.UserContext(), dto.GetOrderRequest{ID: id, UserID: userAuth.ID})
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*OrderController).GetByID")
	}

	return response.Data(ctx, http.StatusOK, res)
}

// List godoc
//
//	@Summary		List orders
//	@Description	List orders of the current user with cursor pagination
//	@Tags			orders
//	@Security		SimpleApiKeyAuth
//	@Param			cursor	query		string	false	"Cursor from previous page"
//	@Param			limit	query		int		false	"Page size (default 20, max 100)"
//	@Success		200		{object}	response.WebResponse[dto.ListOrdersResponse]
//	@Router			/api/orders [get]
func (c *OrderController) List(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	userAuth := ctxuserauth.Get(ctx.UserContext())

	req := dto.ListOrdersRequest{
		UserID: userAuth.ID,
		Cursor: ctx.Query("cursor"),
	}

	if raw := ctx.Query("limit"); raw != "" {
		limit, err := strconv.Atoi(raw)
		if err != nil {
			err = errkit.SetCode(err, http.StatusBadRequest)
			logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
			return errkit.AddFuncName(err, "http.(*OrderController).List")
		}
		req.Limit = limit
	}

	res, err := c.Usecase.List(ctx.UserContext(), req)
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*OrderController).List")
	}

	return response.Data(ctx, http.StatusOK, res)
}

// Cancel godoc
//
//	@Summary		Cancel order
//	@Description	Cancel a pending_payment order of the current user, returning its stock, flash pool and voucher redemption exactly once. Repeating the call on a cancelled order is a no-op success.
//	@Tags			orders
//	@Security		SimpleApiKeyAuth
//	@Param			id	path		int	true	"Order ID"
//	@Success		200	{object}	response.WebResponse[dto.OrderResponse]
//	@Router			/api/orders/{id}/cancel [post]
func (c *OrderController) Cancel(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	userAuth := ctxuserauth.Get(ctx.UserContext())

	id, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*OrderController).Cancel")
	}

	res, err := c.Usecase.Cancel(ctx.UserContext(), dto.CancelOrderRequest{ID: id, UserID: userAuth.ID})
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*OrderController).Cancel")
	}

	return response.Data(ctx, http.StatusOK, res)
}
