package http

import (
	"net/http"
	"strconv"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/inbound/http/response"
	"github.com/Hidayathamir/storee/internal/usecase/wishlistusecase"
	"github.com/Hidayathamir/storee/pkg/ctx/ctxuserauth"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/telemetry"
	"github.com/gofiber/fiber/v2"
)

type WishlistController struct {
	Cfg     *config.Config
	Usecase wishlistusecase.WishlistUsecase
}

func NewWishlistController(cfg *config.Config, usecase wishlistusecase.WishlistUsecase) *WishlistController {
	return &WishlistController{
		Cfg:     cfg,
		Usecase: usecase,
	}
}

func parseWishlistID(ctx *fiber.Ctx, caller string) (int64, error) {
	productID, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return 0, errkit.AddFuncName(err, caller)
	}
	return productID, nil
}

// Add godoc
//
//	@Summary		Add product to wishlist
//	@Description	Add a product to the current user wishlist; repeating the add is a no-op
//	@Tags			wishlist
//	@Security		SimpleApiKeyAuth
//	@Param			id	path		int	true	"Product ID"
//	@Success		200	{object}	response.WebResponse[dto.WishlistItemResponse]
//	@Router			/api/products/{id}/wishlist [post]
func (c *WishlistController) Add(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	userAuth := ctxuserauth.Get(ctx.UserContext())

	productID, err := parseWishlistID(ctx, "http.(*WishlistController).Add")
	if err != nil {
		return err
	}

	res, err := c.Usecase.Add(ctx.UserContext(), dto.AddWishlistItemRequest{Actor: ctxuserauth.Actor(ctx.UserContext()), UserID: userAuth.ID, ProductID: productID})
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*WishlistController).Add")
	}

	return response.Data(ctx, http.StatusOK, res)
}

// Remove godoc
//
//	@Summary		Remove product from wishlist
//	@Description	Remove a product from the current user wishlist; repeating the remove is a no-op
//	@Tags			wishlist
//	@Security		SimpleApiKeyAuth
//	@Param			id	path		int	true	"Product ID"
//	@Success		200	{object}	response.WebResponse[string]
//	@Router			/api/products/{id}/wishlist [delete]
func (c *WishlistController) Remove(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	userAuth := ctxuserauth.Get(ctx.UserContext())

	productID, err := parseWishlistID(ctx, "http.(*WishlistController).Remove")
	if err != nil {
		return err
	}

	if err := c.Usecase.Remove(ctx.UserContext(), dto.RemoveWishlistItemRequest{UserID: userAuth.ID, ProductID: productID}); err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*WishlistController).Remove")
	}

	return response.Data(ctx, http.StatusOK, "ok")
}

// List godoc
//
//	@Summary		List wishlist
//	@Description	List the current user wishlist, newest first, cursor paginated
//	@Tags			wishlist
//	@Security		SimpleApiKeyAuth
//	@Param			cursor	query		string	false	"Cursor"
//	@Param			limit	query		int		false	"Limit"
//	@Success		200		{object}	response.WebResponse[dto.ListWishlistResponse]
//	@Router			/api/wishlist [get]
func (c *WishlistController) List(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	userAuth := ctxuserauth.Get(ctx.UserContext())

	req := dto.ListWishlistRequest{Actor: ctxuserauth.Actor(ctx.UserContext()), UserID: userAuth.ID, Cursor: ctx.Query("cursor"), Limit: ctx.QueryInt("limit", 0)}

	res, err := c.Usecase.List(ctx.UserContext(), req)
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*WishlistController).List")
	}

	return response.Data(ctx, http.StatusOK, res)
}

// GetStatus godoc
//
//	@Summary		Get wishlist status
//	@Description	Report whether a product is in the current user wishlist
//	@Tags			wishlist
//	@Security		SimpleApiKeyAuth
//	@Param			id	path		int	true	"Product ID"
//	@Success		200	{object}	response.WebResponse[dto.WishlistStatusResponse]
//	@Router			/api/products/{id}/wishlist/status [get]
func (c *WishlistController) GetStatus(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	userAuth := ctxuserauth.Get(ctx.UserContext())

	productID, err := parseWishlistID(ctx, "http.(*WishlistController).GetStatus")
	if err != nil {
		return err
	}

	res, err := c.Usecase.GetStatus(ctx.UserContext(), dto.GetWishlistStatusRequest{Actor: ctxuserauth.Actor(ctx.UserContext()), UserID: userAuth.ID, ProductID: productID})
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*WishlistController).GetStatus")
	}

	return response.Data(ctx, http.StatusOK, res)
}
