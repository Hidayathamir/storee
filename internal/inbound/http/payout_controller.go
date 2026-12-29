package http

import (
	"net/http"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/inbound/http/response"
	"github.com/Hidayathamir/storee/internal/usecase/payoutusecase"
	"github.com/Hidayathamir/storee/pkg/ctx/ctxuserauth"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/telemetry"
	"github.com/gofiber/fiber/v2"
)

type PayoutController struct {
	Cfg     *config.Config
	Usecase payoutusecase.PayoutUsecase
}

func NewPayoutController(cfg *config.Config, usecase payoutusecase.PayoutUsecase) *PayoutController {
	return &PayoutController{Cfg: cfg, Usecase: usecase}
}

// Balance godoc
//
//	@Summary		Get seller balance
//	@Description	Money of the current user's own shop: held until an order completes, released after it, paid out, and still available
//	@Tags			orders
//	@Security		SimpleApiKeyAuth
//	@Success		200	{object}	response.WebResponse[dto.SellerBalanceResponse]
//	@Router			/api/orders/_balance [get]
func (c *PayoutController) Balance(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	res, err := c.Usecase.Balance(ctx.UserContext(), ctxuserauth.Get(ctx.UserContext()).ID)
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*PayoutController).Balance")
	}

	return response.Data(ctx, http.StatusOK, res)
}

// Create godoc
//
//	@Summary		Create payout
//	@Description	Move available money of the own shop to a bank account. It is only a record: no bank gets a request. The same request_id never makes a second payout.
//	@Tags			payouts
//	@Security		SimpleApiKeyAuth
//	@Param			request	body		dto.CreatePayoutRequest	true	"Create Payout Request"
//	@Success		200		{object}	response.WebResponse[dto.PayoutResponse]
//	@Router			/api/payouts [post]
func (c *PayoutController) Create(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	req := dto.CreatePayoutRequest{}
	if err := ctx.BodyParser(&req); err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*PayoutController).Create")
	}
	req.SellerID = ctxuserauth.Get(ctx.UserContext()).ID

	res, err := c.Usecase.Create(ctx.UserContext(), req)
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*PayoutController).Create")
	}

	return response.Data(ctx, http.StatusOK, res)
}

// List godoc
//
//	@Summary		List payouts
//	@Description	List the payouts of the own shop, newest first, cursor paginated
//	@Tags			payouts
//	@Security		SimpleApiKeyAuth
//	@Param			cursor	query		string	false	"Cursor"
//	@Param			limit	query		int		false	"Limit"
//	@Success		200		{object}	response.WebResponse[dto.ListPayoutsResponse]
//	@Router			/api/payouts [get]
func (c *PayoutController) List(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	res, err := c.Usecase.List(ctx.UserContext(), dto.ListPayoutsRequest{
		SellerID: ctxuserauth.Get(ctx.UserContext()).ID,
		Cursor:   ctx.Query("cursor"),
		Limit:    ctx.QueryInt("limit", 0),
	})
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*PayoutController).List")
	}

	return response.Data(ctx, http.StatusOK, res)
}
