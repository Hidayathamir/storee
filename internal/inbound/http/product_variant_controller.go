package http

import (
	"net/http"
	"strconv"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/inbound/http/response"
	"github.com/Hidayathamir/storee/internal/usecase/productvariantusecase"
	"github.com/Hidayathamir/storee/pkg/ctx/ctxuserauth"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/telemetry"
	"github.com/gofiber/fiber/v2"
)

type ProductVariantController struct {
	Cfg     *config.Config
	Usecase productvariantusecase.ProductVariantUsecase
}

func NewProductVariantController(cfg *config.Config, usecase productvariantusecase.ProductVariantUsecase) *ProductVariantController {
	return &ProductVariantController{
		Cfg:     cfg,
		Usecase: usecase,
	}
}

// Create godoc
//
//	@Summary		Create product variant
//	@Description	Create a variant with SKU, price, stock and option combinations
//	@Tags			product-variants
//	@Security		SimpleApiKeyAuth
//	@Param			id		path		int								true	"Product ID"
//	@Param			request	body		dto.CreateProductVariantRequest	true	"Create Product Variant Request"
//	@Success		200		{object}	response.WebResponse[dto.ProductVariantResponse]
//	@Router			/api/products/{id}/variants [post]
func (c *ProductVariantController) Create(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	productID, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*ProductVariantController).Create")
	}

	req := dto.CreateProductVariantRequest{}
	err = ctx.BodyParser(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*ProductVariantController).Create")
	}
	req.ProductID = productID
	req.Actor = ctxuserauth.Actor(ctx.UserContext())

	res, err := c.Usecase.Create(ctx.UserContext(), req)
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*ProductVariantController).Create")
	}

	return response.Data(ctx, http.StatusOK, res)
}

// List godoc
//
//	@Summary		List product variants
//	@Description	List variants of one product
//	@Tags			product-variants
//	@Security		SimpleApiKeyAuth
//	@Param			id	path		int	true	"Product ID"
//	@Success		200	{object}	response.WebResponse[dto.ListProductVariantsResponse]
//	@Router			/api/products/{id}/variants [get]
func (c *ProductVariantController) List(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	productID, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*ProductVariantController).List")
	}

	req := dto.ListProductVariantsRequest{ProductID: productID, Actor: ctxuserauth.Actor(ctx.UserContext())}

	res, err := c.Usecase.ListByProduct(ctx.UserContext(), req)
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*ProductVariantController).List")
	}

	return response.Data(ctx, http.StatusOK, res)
}

// Update godoc
//
//	@Summary		Update product variant
//	@Description	Update a variant SKU, price, stock and options
//	@Tags			product-variants
//	@Security		SimpleApiKeyAuth
//	@Param			id		path		int								true	"Variant ID"
//	@Param			request	body		dto.UpdateProductVariantRequest	true	"Update Product Variant Request"
//	@Success		200		{object}	response.WebResponse[dto.ProductVariantResponse]
//	@Router			/api/variants/{id} [put]
func (c *ProductVariantController) Update(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	id, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*ProductVariantController).Update")
	}

	req := dto.UpdateProductVariantRequest{}
	err = ctx.BodyParser(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*ProductVariantController).Update")
	}
	req.ID = id
	req.Actor = ctxuserauth.Actor(ctx.UserContext())

	res, err := c.Usecase.Update(ctx.UserContext(), req)
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*ProductVariantController).Update")
	}

	return response.Data(ctx, http.StatusOK, res)
}

// Delete godoc
//
//	@Summary		Delete product variant
//	@Description	Soft-delete a variant
//	@Tags			product-variants
//	@Security		SimpleApiKeyAuth
//	@Param			id	path		int	true	"Variant ID"
//	@Success		200	{object}	response.WebResponse[string]
//	@Router			/api/variants/{id} [delete]
func (c *ProductVariantController) Delete(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	id, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*ProductVariantController).Delete")
	}

	err = c.Usecase.Delete(ctx.UserContext(), dto.DeleteProductVariantRequest{ID: id, Actor: ctxuserauth.Actor(ctx.UserContext())})
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*ProductVariantController).Delete")
	}

	return response.Data(ctx, http.StatusOK, "OK")
}
