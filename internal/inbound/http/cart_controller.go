package http

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/inbound/http/response"
	"github.com/Hidayathamir/storee/internal/usecase/cartusecase"
	"github.com/Hidayathamir/storee/pkg/ctx/ctxuserauth"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/telemetry"
	"github.com/gofiber/fiber/v2"
)

type CartController struct {
	Cfg     *config.Config
	Usecase cartusecase.CartUsecase
}

func NewCartController(cfg *config.Config, usecase cartusecase.CartUsecase) *CartController {
	return &CartController{
		Cfg:     cfg,
		Usecase: usecase,
	}
}

// Add godoc
//
//	@Summary		Add item to cart
//	@Description	Add a variant to the current user cart; adding the same variant again merges the quantity
//	@Tags			cart
//	@Security		SimpleApiKeyAuth
//	@Param			request	body		dto.AddCartItemRequest	true	"Add Cart Item Request"
//	@Success		200		{object}	response.WebResponse[dto.CartItemResponse]
//	@Router			/api/cart/items [post]
func (c *CartController) Add(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	userAuth := ctxuserauth.Get(ctx.UserContext())

	req := dto.AddCartItemRequest{}
	err := ctx.BodyParser(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*CartController).Add")
	}
	req.UserID = userAuth.ID

	res, err := c.Usecase.AddItem(ctx.UserContext(), req)
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*CartController).Add")
	}

	return response.Data(ctx, http.StatusOK, res)
}

// Get godoc
//
//	@Summary		Get cart
//	@Description	Get the current user cart with live product data and a server-computed total
//	@Tags			cart
//	@Security		SimpleApiKeyAuth
//	@Success		200	{object}	response.WebResponse[dto.CartResponse]
//	@Router			/api/cart [get]
func (c *CartController) Get(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	userAuth := ctxuserauth.Get(ctx.UserContext())

	res, err := c.Usecase.GetCart(ctx.UserContext(), dto.GetCartRequest{UserID: userAuth.ID})
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*CartController).Get")
	}

	return response.Data(ctx, http.StatusOK, res)
}

// Update godoc
//
//	@Summary		Update cart item quantity
//	@Description	Set the quantity of one cart item of the current user
//	@Tags			cart
//	@Security		SimpleApiKeyAuth
//	@Param			id		path		int							true	"Cart Item ID"
//	@Param			request	body		dto.UpdateCartItemRequest	true	"Update Cart Item Request"
//	@Success		200		{object}	response.WebResponse[dto.CartItemResponse]
//	@Router			/api/cart/items/{id} [put]
func (c *CartController) Update(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	userAuth := ctxuserauth.Get(ctx.UserContext())

	id, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*CartController).Update")
	}

	req := dto.UpdateCartItemRequest{}
	err = ctx.BodyParser(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*CartController).Update")
	}
	req.ID = id
	req.UserID = userAuth.ID

	res, err := c.Usecase.UpdateItem(ctx.UserContext(), req)
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*CartController).Update")
	}

	return response.Data(ctx, http.StatusOK, res)
}

// Delete godoc
//
//	@Summary		Remove cart item
//	@Description	Remove one item from the current user cart
//	@Tags			cart
//	@Security		SimpleApiKeyAuth
//	@Param			id	path		int	true	"Cart Item ID"
//	@Success		200	{object}	response.WebResponse[string]
//	@Router			/api/cart/items/{id} [delete]
func (c *CartController) Delete(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	userAuth := ctxuserauth.Get(ctx.UserContext())

	id, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*CartController).Delete")
	}

	req := dto.DeleteCartItemRequest{
		ID:     id,
		UserID: userAuth.ID,
	}
	err = c.Usecase.DeleteItem(ctx.UserContext(), req)
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*CartController).Delete")
	}

	return response.Data(ctx, http.StatusOK, "ok")
}

// Preview godoc
//
//	@Summary		Preview cart totals
//	@Description	Compute subtotal, voucher discount, manual shipping (cost 0) and total for the current cart without reserving stock
//	@Tags			cart
//	@Security		SimpleApiKeyAuth
//	@Param			request	body		dto.CartPreviewRequest	true	"Cart Preview Request"
//	@Success		200		{object}	response.WebResponse[dto.CartPreviewResponse]
//	@Router			/api/cart/preview [post]
func (c *CartController) Preview(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	userAuth := ctxuserauth.Get(ctx.UserContext())

	req := dto.CartPreviewRequest{}
	err := ctx.BodyParser(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*CartController).Preview")
	}
	req.UserID = userAuth.ID

	res, err := c.Usecase.Preview(ctx.UserContext(), req)
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*CartController).Preview")
	}

	return response.Data(ctx, http.StatusOK, res)
}

// ListVouchers godoc
//
//	@Summary		List vouchers for the cart
//	@Description	Vouchers of the platform and of the shops in the cart, with the money they save now. A voucher with a reason cannot be used yet. The best ones come first.
//	@Tags			cart
//	@Security		SimpleApiKeyAuth
//	@Success		200			{object}	response.WebResponse[dto.ListCartVouchersResponse]
//	@Param			item_ids	query		string	false	"IDs of the chosen cart items, with commas; empty means all items"
//	@Router			/api/cart/vouchers [get]
func (c *CartController) ListVouchers(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	userAuth := ctxuserauth.Get(ctx.UserContext())

	req := dto.ListCartVouchersRequest{UserID: userAuth.ID}
	if ids := ctx.Query("item_ids"); ids != "" {
		for id := range strings.SplitSeq(ids, ",") {
			itemID, err := strconv.ParseInt(id, 10, 64)
			if err != nil {
				err = errkit.SetCode(err, http.StatusBadRequest)
				return errkit.AddFuncName(err, "http.(*CartController).ListVouchers")
			}
			req.ItemIDs = append(req.ItemIDs, itemID)
		}
	}

	res, err := c.Usecase.ListVouchers(ctx.UserContext(), req)
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*CartController).ListVouchers")
	}

	return response.Data(ctx, http.StatusOK, res)
}
