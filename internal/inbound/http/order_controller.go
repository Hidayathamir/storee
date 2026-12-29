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
//	@Description	Create one pending_payment order per shop from the current user cart, snapshotting items and decrementing stock. One payment covers all of them.
//	@Tags			orders
//	@Security		SimpleApiKeyAuth
//	@Param			request	body		dto.CreateOrderRequest	true	"Create Order Request"
//	@Success		200		{object}	response.WebResponse[dto.CheckoutResponse]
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
//	@Description	Get one order that the current user bought or sold, with its item snapshots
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

	res, err := c.Usecase.GetByID(ctx.UserContext(), dto.GetOrderRequest{Actor: ctxuserauth.Actor(ctx.UserContext()), ID: id, UserID: userAuth.ID})
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*OrderController).GetByID")
	}

	return response.Data(ctx, http.StatusOK, res)
}

// List godoc
//
//	@Summary		List orders
//	@Description	List orders of the current user with cursor pagination; seller_id scopes to orders containing the caller's items, and scope=all gives an admin every order
//	@Tags			orders
//	@Security		SimpleApiKeyAuth
//	@Param			seller_id	query		int		false	"Seller scope; must equal the current user"
//	@Param			scope		query		string	false	"all, for admins only"
//	@Param			status		query		string	false	"Status filter (pending_payment, paid, cancelled, shipped, completed, return_requested, return_disputed, refunded)"
//	@Param			cursor		query		string	false	"Cursor from previous page"
//	@Param			limit		query		int		false	"Page size (default 20, max 100)"
//	@Success		200			{object}	response.WebResponse[dto.ListOrdersResponse]
//	@Router			/api/orders [get]
func (c *OrderController) List(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	userAuth := ctxuserauth.Get(ctx.UserContext())

	req := dto.ListOrdersRequest{
		Actor:  ctxuserauth.Actor(ctx.UserContext()),
		UserID: userAuth.ID,
		Scope:  dto.ListOrdersScopeBuyer,
		Status: ctx.Query("status"),
		Cursor: ctx.Query("cursor"),
	}

	if ctx.Query("scope") == dto.ListOrdersScopeAll {
		req.Scope = dto.ListOrdersScopeAll
	}

	// The reason seller_id is stamped from the session is because a query
	// value naming another seller must never widen the caller's scope.
	if raw := ctx.Query("seller_id"); raw != "" {
		sellerID, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			err = errkit.SetCode(err, http.StatusBadRequest)
			logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
			return errkit.AddFuncName(err, "http.(*OrderController).List")
		}
		if sellerID != userAuth.ID {
			err = errkit.SetCode(err, http.StatusBadRequest)
			logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
			return errkit.AddFuncName(err, "http.(*OrderController).List")
		}
		req.SellerID = &sellerID
		req.Scope = dto.ListOrdersScopeSeller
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
//	@Description	Cancel a pending_payment order of the current user and every other order of the same checkout, returning stock, flash pool and voucher redemption exactly once. Repeating the call on a cancelled order returns 409.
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

// Balance godoc
//
//	@Summary		Get seller balance
//	@Description	Money of the current user's own shop: held until an order completes, and released after it
//	@Tags			orders
//	@Security		SimpleApiKeyAuth
//	@Success		200	{object}	response.WebResponse[dto.SellerBalanceResponse]
//	@Router			/api/orders/_balance [get]
func (c *OrderController) Balance(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	res, err := c.Usecase.SellerBalance(ctx.UserContext(), ctxuserauth.Get(ctx.UserContext()).ID)
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*OrderController).Balance")
	}

	return response.Data(ctx, http.StatusOK, res)
}

// Dashboard godoc
//
//	@Summary		Get seller dashboard
//	@Description	Sales, best products and open tasks of the current user's own shop. It counts paid orders that were not cancelled or refunded, by day of payment (UTC+7).
//	@Tags			orders
//	@Security		SimpleApiKeyAuth
//	@Param			days	query		int	false	"Length of the period, today included"	Enums(7, 30, 90)	default(7)
//	@Success		200		{object}	response.WebResponse[dto.SellerDashboardResponse]
//	@Router			/api/orders/_dashboard [get]
func (c *OrderController) Dashboard(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	req := dto.GetSellerDashboardRequest{
		SellerID: ctxuserauth.Get(ctx.UserContext()).ID,
		Days:     ctx.QueryInt("days", 7),
	}
	res, err := c.Usecase.SellerDashboard(ctx.UserContext(), req)
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*OrderController).Dashboard")
	}

	return response.Data(ctx, http.StatusOK, res)
}
