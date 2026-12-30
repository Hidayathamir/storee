package http

import (
	"net/http"
	"strconv"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/inbound/http/response"
	"github.com/Hidayathamir/storee/internal/usecase/voucherusecase"
	"github.com/Hidayathamir/storee/pkg/ctx/ctxuserauth"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/telemetry"
	"github.com/gofiber/fiber/v2"
)

type VoucherController struct {
	Cfg     *config.Config
	Usecase voucherusecase.VoucherUsecase
}

func NewVoucherController(cfg *config.Config, usecase voucherusecase.VoucherUsecase) *VoucherController {
	return &VoucherController{
		Cfg:     cfg,
		Usecase: usecase,
	}
}

// Create godoc
//
//	@Summary		Create voucher
//	@Description	Create a voucher with amount or percent discount, minimum spend and expiry
//	@Tags			vouchers
//	@Security		SimpleApiKeyAuth
//	@Param			request	body		dto.CreateVoucherRequest	true	"Create Voucher Request"
//	@Success		200		{object}	response.WebResponse[dto.VoucherResponse]
//	@Router			/api/vouchers [post]
func (c *VoucherController) Create(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	req := dto.CreateVoucherRequest{}
	err := ctx.BodyParser(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*VoucherController).Create")
	}

	req.Actor = ctxuserauth.Actor(ctx.UserContext())

	res, err := c.Usecase.Create(ctx.UserContext(), req)
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*VoucherController).Create")
	}

	return response.Data(ctx, http.StatusOK, res)
}

// Update godoc
//
//	@Summary		Update voucher
//	@Description	Update a voucher that has not been redeemed yet
//	@Tags			vouchers
//	@Security		SimpleApiKeyAuth
//	@Param			id		path		int							true	"Voucher ID"
//	@Param			request	body		dto.UpdateVoucherRequest	true	"Update Voucher Request"
//	@Success		200		{object}	response.WebResponse[dto.VoucherResponse]
//	@Router			/api/vouchers/{id} [put]
func (c *VoucherController) Update(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	id, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*VoucherController).Update")
	}

	req := dto.UpdateVoucherRequest{}
	err = ctx.BodyParser(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*VoucherController).Update")
	}
	req.ID = id
	req.Actor = ctxuserauth.Actor(ctx.UserContext())

	res, err := c.Usecase.Update(ctx.UserContext(), req)
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*VoucherController).Update")
	}

	return response.Data(ctx, http.StatusOK, res)
}

// Delete godoc
//
//	@Summary		Delete voucher
//	@Description	Soft-delete a voucher so its code can be reused
//	@Tags			vouchers
//	@Security		SimpleApiKeyAuth
//	@Param			id	path		int	true	"Voucher ID"
//	@Success		200	{object}	response.WebResponse[string]
//	@Router			/api/vouchers/{id} [delete]
func (c *VoucherController) Delete(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	id, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*VoucherController).Delete")
	}

	req := dto.DeleteVoucherRequest{ID: id, Actor: ctxuserauth.Actor(ctx.UserContext())}
	err = c.Usecase.Delete(ctx.UserContext(), req)
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*VoucherController).Delete")
	}

	return response.Data(ctx, http.StatusOK, "ok")
}

// GetByID godoc
//
//	@Summary		Get voucher
//	@Description	Get one voucher by ID
//	@Tags			vouchers
//	@Security		SimpleApiKeyAuth
//	@Param			id	path		int	true	"Voucher ID"
//	@Success		200	{object}	response.WebResponse[dto.VoucherResponse]
//	@Router			/api/vouchers/{id} [get]
func (c *VoucherController) GetByID(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	id, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*VoucherController).GetByID")
	}

	res, err := c.Usecase.GetByID(ctx.UserContext(), dto.GetVoucherRequest{ID: id})
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*VoucherController).GetByID")
	}

	return response.Data(ctx, http.StatusOK, res)
}

// List godoc
//
//	@Summary		List vouchers
//	@Description	List vouchers with cursor pagination
//	@Tags			vouchers
//	@Security		SimpleApiKeyAuth
//	@Param			seller_id	query		int		false	"Seller ID filter"
//	@Param			cursor		query		string	false	"Cursor from previous page"
//	@Param			limit		query		int		false	"Page size (default 20, max 100)"
//	@Success		200			{object}	response.WebResponse[dto.ListVouchersResponse]
//	@Router			/api/vouchers [get]
func (c *VoucherController) List(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	req := dto.ListVouchersRequest{Cursor: ctx.Query("cursor")}
	if raw := ctx.Query("limit"); raw != "" {
		limit, err := strconv.Atoi(raw)
		if err != nil {
			err = errkit.SetCode(err, http.StatusBadRequest)
			logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
			return errkit.AddFuncName(err, "http.(*VoucherController).List")
		}
		req.Limit = limit
	}

	sellerID, err := queryInt64(ctx, "seller_id")
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*VoucherController).List")
	}
	req.SellerID = sellerID

	res, err := c.Usecase.List(ctx.UserContext(), req)
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*VoucherController).List")
	}

	return response.Data(ctx, http.StatusOK, res)
}

// ListOfShop godoc
//
//	@Summary		List the vouchers of a shop
//	@Description	The vouchers of a shop that work now, for its visitors
//	@Tags			vouchers
//	@Param			id	path		int	true	"Seller ID"
//	@Success		200	{object}	response.WebResponse[dto.ListVouchersResponse]
//	@Router			/api/users/{id}/vouchers [get]
func (c *VoucherController) ListOfShop(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	id, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*VoucherController).ListOfShop")
	}

	res, err := c.Usecase.ListOfShop(ctx.UserContext(), dto.ListShopVouchersRequest{SellerID: id})
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*VoucherController).ListOfShop")
	}

	return response.Data(ctx, http.StatusOK, res)
}
