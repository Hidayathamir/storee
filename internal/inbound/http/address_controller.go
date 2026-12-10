package http

import (
	"net/http"
	"strconv"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/inbound/http/response"
	"github.com/Hidayathamir/storee/internal/usecase/addressusecase"
	"github.com/Hidayathamir/storee/pkg/ctx/ctxuserauth"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/telemetry"
	"github.com/gofiber/fiber/v2"
)

type AddressController struct {
	Cfg     *config.Config
	Usecase addressusecase.AddressUsecase
}

func NewAddressController(cfg *config.Config, usecase addressusecase.AddressUsecase) *AddressController {
	return &AddressController{
		Cfg:     cfg,
		Usecase: usecase,
	}
}

// Create godoc
//
//	@Summary		Create address
//	@Description	Create a shipping address for the current user
//	@Tags			addresses
//	@Security		SimpleApiKeyAuth
//	@Param			request	body		dto.CreateAddressRequest	true	"Create Address Request"
//	@Success		200		{object}	response.WebResponse[dto.AddressResponse]
//	@Router			/api/addresses [post]
func (c *AddressController) Create(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	userAuth := ctxuserauth.Get(ctx.UserContext())

	req := dto.CreateAddressRequest{}
	err := ctx.BodyParser(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*AddressController).Create")
	}

	req.UserID = userAuth.ID

	res, err := c.Usecase.Create(ctx.UserContext(), req)
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*AddressController).Create")
	}

	return response.Data(ctx, http.StatusOK, res)
}

// List godoc
//
//	@Summary		List addresses
//	@Description	List shipping addresses of the current user
//	@Tags			addresses
//	@Security		SimpleApiKeyAuth
//	@Success		200	{object}	response.WebResponse[[]dto.AddressResponse]
//	@Router			/api/addresses [get]
func (c *AddressController) List(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	userAuth := ctxuserauth.Get(ctx.UserContext())

	req := dto.ListAddressesRequest{
		UserID: userAuth.ID,
	}

	res, err := c.Usecase.List(ctx.UserContext(), req)
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*AddressController).List")
	}

	return response.Data(ctx, http.StatusOK, res)
}

// Update godoc
//
//	@Summary		Update address
//	@Description	Update a shipping address of the current user
//	@Tags			addresses
//	@Security		SimpleApiKeyAuth
//	@Param			id		path		int							true	"Address ID"
//	@Param			request	body		dto.UpdateAddressRequest	true	"Update Address Request"
//	@Success		200		{object}	response.WebResponse[dto.AddressResponse]
//	@Router			/api/addresses/{id} [put]
func (c *AddressController) Update(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	userAuth := ctxuserauth.Get(ctx.UserContext())

	id, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*AddressController).Update")
	}

	req := dto.UpdateAddressRequest{}
	err = ctx.BodyParser(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*AddressController).Update")
	}

	req.ID = id
	req.UserID = userAuth.ID

	res, err := c.Usecase.Update(ctx.UserContext(), req)
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*AddressController).Update")
	}

	return response.Data(ctx, http.StatusOK, res)
}

// Delete godoc
//
//	@Summary		Delete address
//	@Description	Delete a shipping address of the current user
//	@Tags			addresses
//	@Security		SimpleApiKeyAuth
//	@Param			id	path		int	true	"Address ID"
//	@Success		200	{object}	response.WebResponse[string]
//	@Router			/api/addresses/{id} [delete]
func (c *AddressController) Delete(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	userAuth := ctxuserauth.Get(ctx.UserContext())

	id, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*AddressController).Delete")
	}

	req := dto.DeleteAddressRequest{
		ID:     id,
		UserID: userAuth.ID,
	}

	err = c.Usecase.Delete(ctx.UserContext(), req)
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*AddressController).Delete")
	}

	return response.Data(ctx, http.StatusOK, "ok")
}

// SetDefault godoc
//
//	@Summary		Set default address
//	@Description	Mark a shipping address of the current user as the default
//	@Tags			addresses
//	@Security		SimpleApiKeyAuth
//	@Param			id	path		int	true	"Address ID"
//	@Success		200	{object}	response.WebResponse[dto.AddressResponse]
//	@Router			/api/addresses/{id}/default [put]
func (c *AddressController) SetDefault(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	userAuth := ctxuserauth.Get(ctx.UserContext())

	id, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*AddressController).SetDefault")
	}

	req := dto.SetDefaultAddressRequest{
		ID:     id,
		UserID: userAuth.ID,
	}

	res, err := c.Usecase.SetDefault(ctx.UserContext(), req)
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*AddressController).SetDefault")
	}

	return response.Data(ctx, http.StatusOK, res)
}
