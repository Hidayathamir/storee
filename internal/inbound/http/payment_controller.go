package http

import (
	"net/http"
	"strconv"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/inbound/http/response"
	"github.com/Hidayathamir/storee/internal/usecase/paymentusecase"
	"github.com/Hidayathamir/storee/pkg/ctx/ctxuserauth"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/telemetry"
	"github.com/gofiber/fiber/v2"
)

type PaymentController struct {
	Cfg     *config.Config
	Usecase paymentusecase.PaymentUsecase
}

func NewPaymentController(cfg *config.Config, usecase paymentusecase.PaymentUsecase) *PaymentController {
	return &PaymentController{
		Cfg:     cfg,
		Usecase: usecase,
	}
}

// Pay godoc
//
//	@Summary		Pay order
//	@Description	Create one mock payment for a pending_payment order and every other order of the same checkout, or return the existing pending one
//	@Tags			payments
//	@Security		SimpleApiKeyAuth
//	@Param			id		path		int							true	"Order ID"
//	@Param			request	body		dto.CreatePaymentRequest	false	"Pay Order Request"
//	@Success		200		{object}	response.WebResponse[dto.PaymentResponse]
//	@Router			/api/orders/{id}/pay [post]
func (c *PaymentController) Pay(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	userAuth := ctxuserauth.Get(ctx.UserContext())

	orderID, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*PaymentController).Pay")
	}

	req := dto.CreatePaymentRequest{OrderID: orderID, UserID: userAuth.ID}
	if len(ctx.Body()) > 0 {
		if err := ctx.BodyParser(&req); err != nil {
			err = errkit.SetCode(err, http.StatusBadRequest)
			logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
			return errkit.AddFuncName(err, "http.(*PaymentController).Pay")
		}
		req.OrderID = orderID
		req.UserID = userAuth.ID
	}

	res, err := c.Usecase.Pay(ctx.UserContext(), req)
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*PaymentController).Pay")
	}

	return response.Data(ctx, http.StatusOK, res)
}

// Confirm godoc
//
//	@Summary		Confirm payment
//	@Description	Simulate the mock gateway callback; idempotent and flips every order of the checkout to paid
//	@Tags			payments
//	@Param			id		path		int		true	"Payment ID"
//	@Param			token	query		string	false	"Payment token"
//	@Success		200		{object}	response.WebResponse[dto.PaymentResponse]
//	@Router			/api/payments/{id}/confirm [post]
func (c *PaymentController) Confirm(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	id, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*PaymentController).Confirm")
	}

	req := dto.ConfirmPaymentRequest{ID: id, Token: ctx.Query("token")}
	if len(ctx.Body()) > 0 {
		bodyReq := dto.ConfirmPaymentRequest{}
		if err := ctx.BodyParser(&bodyReq); err == nil && bodyReq.Token != "" {
			req.Token = bodyReq.Token
		}
		req.ID = id
	}

	res, err := c.Usecase.Confirm(ctx.UserContext(), req)
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*PaymentController).Confirm")
	}

	return response.Data(ctx, http.StatusOK, res)
}
