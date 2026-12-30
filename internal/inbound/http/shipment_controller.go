package http

import (
	"net/http"
	"strconv"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/inbound/http/response"
	"github.com/Hidayathamir/storee/internal/usecase/shipmentusecase"
	"github.com/Hidayathamir/storee/pkg/ctx/ctxuserauth"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/telemetry"
	"github.com/gofiber/fiber/v2"
)

type ShipmentController struct {
	Cfg     *config.Config
	Usecase shipmentusecase.ShipmentUsecase
}

func NewShipmentController(cfg *config.Config, usecase shipmentusecase.ShipmentUsecase) *ShipmentController {
	return &ShipmentController{
		Cfg:     cfg,
		Usecase: usecase,
	}
}

// Create godoc
//
//	@Summary		Ship order
//	@Description	Create the shipment for a paid order and flip the order to shipped
//	@Tags			shipments
//	@Security		SimpleApiKeyAuth
//	@Param			id		path		int							true	"Order ID"
//	@Param			request	body		dto.CreateShipmentRequest	true	"Create Shipment Request"
//	@Success		200		{object}	response.WebResponse[dto.ShipmentResponse]
//	@Router			/api/orders/{id}/shipments [post]
func (c *ShipmentController) Create(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	orderID, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*ShipmentController).Create")
	}

	req := dto.CreateShipmentRequest{OrderID: orderID}
	if err := ctx.BodyParser(&req); err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*ShipmentController).Create")
	}
	req.OrderID = orderID
	req.Actor = ctxuserauth.Actor(ctx.UserContext())

	res, err := c.Usecase.Create(ctx.UserContext(), req)
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*ShipmentController).Create")
	}

	return response.Data(ctx, http.StatusOK, res)
}

// Complete godoc
//
//	@Summary		Confirm receipt
//	@Description	Confirm delivery of a shipped order, flipping shipment and order to completed
//	@Tags			shipments
//	@Security		SimpleApiKeyAuth
//	@Param			id	path		int	true	"Order ID"
//	@Success		200	{object}	response.WebResponse[dto.ShipmentResponse]
//	@Router			/api/orders/{id}/complete [post]
func (c *ShipmentController) Complete(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	userAuth := ctxuserauth.Get(ctx.UserContext())

	orderID, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*ShipmentController).Complete")
	}

	req := dto.CompleteShipmentRequest{OrderID: orderID, UserID: userAuth.ID}

	res, err := c.Usecase.Complete(ctx.UserContext(), req)
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*ShipmentController).Complete")
	}

	return response.Data(ctx, http.StatusOK, res)
}

// GetByOrderID godoc
//
//	@Summary		Get shipment
//	@Description	Get the shipment of one order of the current user
//	@Tags			shipments
//	@Security		SimpleApiKeyAuth
//	@Param			id	path		int	true	"Order ID"
//	@Success		200	{object}	response.WebResponse[dto.ShipmentResponse]
//	@Router			/api/orders/{id}/shipment [get]
func (c *ShipmentController) GetByOrderID(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	userAuth := ctxuserauth.Get(ctx.UserContext())

	orderID, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*ShipmentController).GetByOrderID")
	}

	res, err := c.Usecase.GetByOrderID(ctx.UserContext(), dto.GetShipmentRequest{Actor: ctxuserauth.Actor(ctx.UserContext()), OrderID: orderID, UserID: userAuth.ID})
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*ShipmentController).GetByOrderID")
	}

	return response.Data(ctx, http.StatusOK, res)
}

// RequestReturn godoc
//
//	@Summary		Request a return
//	@Description	The buyer of a shipped order asks for the money back. Without an answer of the seller in time, the buyer gets the refund.
//	@Tags			shipments
//	@Security		SimpleApiKeyAuth
//	@Param			id		path		int							true	"Order ID"
//	@Param			request	body		dto.RequestReturnRequest	true	"Request"
//	@Success		200		{object}	response.WebResponse[dto.ReturnResponse]
//	@Router			/api/orders/{id}/return [post]
func (c *ShipmentController) RequestReturn(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	orderID, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*ShipmentController).RequestReturn")
	}

	req := dto.RequestReturnRequest{}
	if err := ctx.BodyParser(&req); err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*ShipmentController).RequestReturn")
	}
	req.OrderID = orderID
	req.UserID = ctxuserauth.Get(ctx.UserContext()).ID

	res, err := c.Usecase.RequestReturn(ctx.UserContext(), req)
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*ShipmentController).RequestReturn")
	}

	return response.Data(ctx, http.StatusOK, res)
}

// DisputeReturn godoc
//
//	@Summary		Dispute a return
//	@Description	The seller does not agree, and an admin decides
//	@Tags			shipments
//	@Security		SimpleApiKeyAuth
//	@Param			id		path		int							true	"Order ID"
//	@Param			request	body		dto.DisputeReturnRequest	true	"Request"
//	@Success		200		{object}	response.WebResponse[dto.ReturnResponse]
//	@Router			/api/orders/{id}/return/dispute [post]
func (c *ShipmentController) DisputeReturn(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	orderID, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*ShipmentController).DisputeReturn")
	}

	req := dto.DisputeReturnRequest{}
	if err := ctx.BodyParser(&req); err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*ShipmentController).DisputeReturn")
	}
	req.Actor = ctxuserauth.Actor(ctx.UserContext())
	req.OrderID = orderID

	res, err := c.Usecase.DisputeReturn(ctx.UserContext(), req)
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*ShipmentController).DisputeReturn")
	}

	return response.Data(ctx, http.StatusOK, res)
}

// ApproveReturn godoc
//
//	@Summary		Approve a return
//	@Description	The seller or an admin refunds the buyer
//	@Tags			shipments
//	@Security		SimpleApiKeyAuth
//	@Param			id		path		int						true	"Order ID"
//	@Param			request	body		dto.DecideReturnRequest	false	"Reason of an admin, for the buyer and the seller"
//	@Success		200		{object}	response.WebResponse[dto.ReturnResponse]
//	@Router			/api/orders/{id}/return/approve [post]
func (c *ShipmentController) ApproveReturn(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	orderID, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*ShipmentController).ApproveReturn")
	}

	req := dto.DecideReturnRequest{}
	// The reason an empty body is allowed is because a seller approves without a note.
	if len(ctx.Body()) > 0 {
		if err := ctx.BodyParser(&req); err != nil {
			err = errkit.SetCode(err, http.StatusBadRequest)
			logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
			return errkit.AddFuncName(err, "http.(*ShipmentController).ApproveReturn")
		}
	}
	req.Actor = ctxuserauth.Actor(ctx.UserContext())
	req.OrderID = orderID

	res, err := c.Usecase.ApproveReturn(ctx.UserContext(), req)
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*ShipmentController).ApproveReturn")
	}

	return response.Data(ctx, http.StatusOK, res)
}

// RejectReturn godoc
//
//	@Summary		Reject a return
//	@Description	An admin completes a disputed order, so the seller gets the money
//	@Tags			shipments
//	@Security		SimpleApiKeyAuth
//	@Param			id		path		int						true	"Order ID"
//	@Param			request	body		dto.DecideReturnRequest	true	"Reason of an admin, for the buyer and the seller"
//	@Success		200		{object}	response.WebResponse[dto.ReturnResponse]
//	@Router			/api/orders/{id}/return/reject [post]
func (c *ShipmentController) RejectReturn(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	orderID, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*ShipmentController).RejectReturn")
	}

	req := dto.DecideReturnRequest{}
	// The reason an empty body is allowed is because a seller approves without a note.
	if len(ctx.Body()) > 0 {
		if err := ctx.BodyParser(&req); err != nil {
			err = errkit.SetCode(err, http.StatusBadRequest)
			logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
			return errkit.AddFuncName(err, "http.(*ShipmentController).RejectReturn")
		}
	}
	req.Actor = ctxuserauth.Actor(ctx.UserContext())
	req.OrderID = orderID

	res, err := c.Usecase.RejectReturn(ctx.UserContext(), req)
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*ShipmentController).RejectReturn")
	}

	return response.Data(ctx, http.StatusOK, res)
}
