package http

import (
	"net/http"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/inbound/http/response"
	"github.com/Hidayathamir/storee/internal/usecase/productreportusecase"
	"github.com/Hidayathamir/storee/pkg/ctx/ctxuserauth"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/telemetry"
	"github.com/gofiber/fiber/v2"
)

type ProductReportController struct {
	Config  *config.Config
	Usecase productreportusecase.ProductReportUsecase
}

func NewProductReportController(cfg *config.Config, usecase productreportusecase.ProductReportUsecase) *ProductReportController {
	return &ProductReportController{
		Config:  cfg,
		Usecase: usecase,
	}
}

// List godoc
//
//	@Summary		List product reports
//	@Description	List open or resolved reports, newest first. Admins only.
//	@Tags			products
//	@Security		SimpleApiKeyAuth
//	@Param			resolved	query		bool	false	"List the resolved reports"
//	@Param			before_id	query		int		false	"Id of the last report of the previous page"
//	@Param			limit		query		int		false	"1 to 50, default 20"
//	@Success		200			{object}	response.WebResponse[dto.ListProductReportsResponse]
//	@Router			/api/products/_reports [get]
func (c *ProductReportController) List(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	req := dto.ListProductReportsRequest{Resolved: ctx.QueryBool("resolved"), BeforeID: int64(ctx.QueryInt("before_id")), Limit: ctx.QueryInt("limit")}
	res, err := c.Usecase.List(ctx.UserContext(), req)
	if err != nil {
		return errkit.AddFuncName(err, "http.(*ProductReportController).List")
	}
	return response.Data(ctx, http.StatusOK, res)
}

// Create godoc
//
//	@Summary	Report a product to the admins
//	@Tags		products
//	@Security	SimpleApiKeyAuth
//	@Param		id		path		int								true	"Product ID"
//	@Param		request	body		dto.CreateProductReportRequest	true	"Request"
//	@Success	200		{object}	response.WebResponse[string]
//	@Router		/api/products/{id}/reports [post]
func (c *ProductReportController) Create(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	const site = "http.(*ProductReportController).Create"
	id, err := ctx.ParamsInt("id")
	if err != nil {
		return errkit.AddFuncName(errkit.SetCode(err, http.StatusBadRequest), site)
	}
	req := dto.CreateProductReportRequest{}
	if err := ctx.BodyParser(&req); err != nil {
		return errkit.AddFuncName(errkit.SetCode(err, http.StatusBadRequest), site)
	}
	req.UserID, req.ProductID = ctxuserauth.Get(ctx.UserContext()).ID, int64(id)
	if err := c.Usecase.Create(ctx.UserContext(), req); err != nil {
		return errkit.AddFuncName(err, site)
	}
	return response.Data(ctx, http.StatusOK, "ok")
}

// Resolve godoc
//
//	@Summary	Close a report and keep the product. Admins only.
//	@Tags		products
//	@Security	SimpleApiKeyAuth
//	@Param		id	path		int	true	"Report ID"
//	@Success	200	{object}	response.WebResponse[string]
//	@Router		/api/products/_reports/{id}/resolve [put]
func (c *ProductReportController) Resolve(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	const site = "http.(*ProductReportController).Resolve"
	id, err := ctx.ParamsInt("id")
	if err != nil {
		return errkit.AddFuncName(errkit.SetCode(err, http.StatusBadRequest), site)
	}
	req := dto.ResolveProductReportRequest{AdminID: ctxuserauth.Get(ctx.UserContext()).ID, ID: int64(id)}
	if err := c.Usecase.Resolve(ctx.UserContext(), req); err != nil {
		return errkit.AddFuncName(err, site)
	}
	return response.Data(ctx, http.StatusOK, "ok")
}

// RemoveProduct godoc
//
//	@Summary	Take a product down and tell the seller why. Admins only.
//	@Tags		products
//	@Security	SimpleApiKeyAuth
//	@Param		id		path		int							true	"Product ID"
//	@Param		request	body		dto.RemoveProductRequest	true	"Request"
//	@Success	200		{object}	response.WebResponse[string]
//	@Router		/api/products/{id}/removal [put]
func (c *ProductReportController) RemoveProduct(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	const site = "http.(*ProductReportController).RemoveProduct"
	id, err := ctx.ParamsInt("id")
	if err != nil {
		return errkit.AddFuncName(errkit.SetCode(err, http.StatusBadRequest), site)
	}
	req := dto.RemoveProductRequest{}
	if err := ctx.BodyParser(&req); err != nil {
		return errkit.AddFuncName(errkit.SetCode(err, http.StatusBadRequest), site)
	}
	req.AdminID, req.ProductID = ctxuserauth.Get(ctx.UserContext()).ID, int64(id)
	if err := c.Usecase.RemoveProduct(ctx.UserContext(), req); err != nil {
		return errkit.AddFuncName(err, site)
	}
	return response.Data(ctx, http.StatusOK, "ok")
}

// RestoreProduct godoc
//
//	@Summary	Put a removed product back for sale. Admins only.
//	@Tags		products
//	@Security	SimpleApiKeyAuth
//	@Param		id	path		int	true	"Product ID"
//	@Success	200	{object}	response.WebResponse[string]
//	@Router		/api/products/{id}/removal [delete]
func (c *ProductReportController) RestoreProduct(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	const site = "http.(*ProductReportController).RestoreProduct"
	id, err := ctx.ParamsInt("id")
	if err != nil {
		return errkit.AddFuncName(errkit.SetCode(err, http.StatusBadRequest), site)
	}
	req := dto.RestoreProductRequest{ProductID: int64(id)}
	if err := c.Usecase.RestoreProduct(ctx.UserContext(), req); err != nil {
		return errkit.AddFuncName(err, site)
	}
	return response.Data(ctx, http.StatusOK, "ok")
}
