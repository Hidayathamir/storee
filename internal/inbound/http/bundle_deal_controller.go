package http

import (
	"net/http"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/inbound/http/response"
	"github.com/Hidayathamir/storee/internal/usecase/bundledealusecase"
	"github.com/Hidayathamir/storee/pkg/ctx/ctxuserauth"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/telemetry"
	"github.com/gofiber/fiber/v2"
)

type BundleDealController struct {
	Config  *config.Config
	Usecase bundledealusecase.BundleDealUsecase
}

func NewBundleDealController(cfg *config.Config, usecase bundledealusecase.BundleDealUsecase) *BundleDealController {
	return &BundleDealController{
		Config:  cfg,
		Usecase: usecase,
	}
}

// Create godoc
//
//	@Summary	Start or plan a bundle deal of your shop
//	@Tags		bundle-deals
//	@Security	SimpleApiKeyAuth
//	@Param		request	body		dto.CreateBundleDealRequest	true	"Request"
//	@Success	200		{object}	response.WebResponse[string]
//	@Router		/api/bundle-deals [post]
func (c *BundleDealController) Create(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	const site = "http.(*BundleDealController).Create"
	req := dto.CreateBundleDealRequest{}
	if err := ctx.BodyParser(&req); err != nil {
		return errkit.AddFuncName(errkit.SetCode(err, http.StatusBadRequest), site)
	}
	req.SellerID = ctxuserauth.Get(ctx.UserContext()).ID
	if err := c.Usecase.Create(ctx.UserContext(), req); err != nil {
		return errkit.AddFuncName(err, site)
	}
	return response.Data(ctx, http.StatusOK, "ok")
}

// Update godoc
//
//	@Summary	Change a planned or running bundle deal of your shop
//	@Tags		bundle-deals
//	@Security	SimpleApiKeyAuth
//	@Param		id		path		int							true	"Deal ID"
//	@Param		request	body		dto.UpdateBundleDealRequest	true	"Request"
//	@Success	200		{object}	response.WebResponse[string]
//	@Router		/api/bundle-deals/{id} [put]
func (c *BundleDealController) Update(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	const site = "http.(*BundleDealController).Update"
	id, err := ctx.ParamsInt("id")
	if err != nil {
		return errkit.AddFuncName(errkit.SetCode(err, http.StatusBadRequest), site)
	}
	req := dto.UpdateBundleDealRequest{}
	if err := ctx.BodyParser(&req); err != nil {
		return errkit.AddFuncName(errkit.SetCode(err, http.StatusBadRequest), site)
	}
	req.ID, req.SellerID = int64(id), ctxuserauth.Get(ctx.UserContext()).ID
	if err := c.Usecase.Update(ctx.UserContext(), req); err != nil {
		return errkit.AddFuncName(err, site)
	}
	return response.Data(ctx, http.StatusOK, "ok")
}

// Delete godoc
//
//	@Summary	Stop a bundle deal of your shop
//	@Tags		bundle-deals
//	@Security	SimpleApiKeyAuth
//	@Param		id	path		int	true	"Deal ID"
//	@Success	200	{object}	response.WebResponse[string]
//	@Router		/api/bundle-deals/{id} [delete]
func (c *BundleDealController) Delete(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	const site = "http.(*BundleDealController).Delete"
	id, err := ctx.ParamsInt("id")
	if err != nil {
		return errkit.AddFuncName(errkit.SetCode(err, http.StatusBadRequest), site)
	}
	if err := c.Usecase.Delete(ctx.UserContext(), dto.DeleteBundleDealRequest{SellerID: ctxuserauth.Get(ctx.UserContext()).ID, ID: int64(id)}); err != nil {
		return errkit.AddFuncName(err, site)
	}
	return response.Data(ctx, http.StatusOK, "ok")
}

// ListOwn godoc
//
//	@Summary	List the bundle deals of your shop
//	@Tags		bundle-deals
//	@Security	SimpleApiKeyAuth
//	@Success	200	{object}	response.WebResponse[dto.ListBundleDealsResponse]
//	@Router		/api/bundle-deals [get]
func (c *BundleDealController) ListOwn(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	const site = "http.(*BundleDealController).ListOwn"
	res, err := c.Usecase.ListOwn(ctx.UserContext(), dto.ListBundleDealsRequest{SellerID: ctxuserauth.Get(ctx.UserContext()).ID})
	if err != nil {
		return errkit.AddFuncName(err, site)
	}
	return response.Data(ctx, http.StatusOK, res)
}

// ListOfProduct godoc
//
//	@Summary	Get the bundle deal of a product that runs now
//	@Tags		bundle-deals
//	@Security	SimpleApiKeyAuth
//	@Param		id	path		int	true	"Product ID"
//	@Success	200	{object}	response.WebResponse[dto.ListBundleDealsResponse]
//	@Router		/api/products/{id}/bundle-deals [get]
func (c *BundleDealController) ListOfProduct(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	const site = "http.(*BundleDealController).ListOfProduct"
	id, err := ctx.ParamsInt("id")
	if err != nil {
		return errkit.AddFuncName(errkit.SetCode(err, http.StatusBadRequest), site)
	}
	res, err := c.Usecase.ListOfProduct(ctx.UserContext(), dto.ListProductBundleDealsRequest{ProductID: int64(id)})
	if err != nil {
		return errkit.AddFuncName(err, site)
	}
	return response.Data(ctx, http.StatusOK, res)
}
