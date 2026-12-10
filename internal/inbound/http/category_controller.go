package http

import (
	"net/http"
	"strconv"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/inbound/http/response"
	"github.com/Hidayathamir/storee/internal/usecase/categoryusecase"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/telemetry"
	"github.com/gofiber/fiber/v2"
)

type CategoryController struct {
	Cfg     *config.Config
	Usecase categoryusecase.CategoryUsecase
}

func NewCategoryController(cfg *config.Config, usecase categoryusecase.CategoryUsecase) *CategoryController {
	return &CategoryController{
		Cfg:     cfg,
		Usecase: usecase,
	}
}

// Create godoc
//
//	@Summary		Create category
//	@Description	Create a category, optionally under a parent category
//	@Tags			categories
//	@Security		SimpleApiKeyAuth
//	@Param			request	body		dto.CreateCategoryRequest	true	"Create Category Request"
//	@Success		200		{object}	response.WebResponse[dto.CategoryResponse]
//	@Router			/api/categories [post]
func (c *CategoryController) Create(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	req := dto.CreateCategoryRequest{}
	err := ctx.BodyParser(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*CategoryController).Create")
	}

	res, err := c.Usecase.Create(ctx.UserContext(), req)
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*CategoryController).Create")
	}

	return response.Data(ctx, http.StatusOK, res)
}

// Tree godoc
//
//	@Summary		List category tree
//	@Description	List all categories as a tree of roots with nested children
//	@Tags			categories
//	@Security		SimpleApiKeyAuth
//	@Success		200	{object}	response.WebResponse[[]dto.CategoryResponse]
//	@Router			/api/categories [get]
func (c *CategoryController) Tree(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	res, err := c.Usecase.Tree(ctx.UserContext())
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*CategoryController).Tree")
	}

	return response.Data(ctx, http.StatusOK, res)
}

// Update godoc
//
//	@Summary		Update category
//	@Description	Update a category
//	@Tags			categories
//	@Security		SimpleApiKeyAuth
//	@Param			id		path		int							true	"Category ID"
//	@Param			request	body		dto.UpdateCategoryRequest	true	"Update Category Request"
//	@Success		200		{object}	response.WebResponse[dto.CategoryResponse]
//	@Router			/api/categories/{id} [put]
func (c *CategoryController) Update(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	id, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*CategoryController).Update")
	}

	req := dto.UpdateCategoryRequest{}
	err = ctx.BodyParser(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*CategoryController).Update")
	}

	req.ID = id

	res, err := c.Usecase.Update(ctx.UserContext(), req)
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*CategoryController).Update")
	}

	return response.Data(ctx, http.StatusOK, res)
}

// Delete godoc
//
//	@Summary		Delete category
//	@Description	Delete a category that has no children and no products
//	@Tags			categories
//	@Security		SimpleApiKeyAuth
//	@Param			id	path		int	true	"Category ID"
//	@Success		200	{object}	response.WebResponse[string]
//	@Router			/api/categories/{id} [delete]
func (c *CategoryController) Delete(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	id, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*CategoryController).Delete")
	}

	req := dto.DeleteCategoryRequest{
		ID: id,
	}

	err = c.Usecase.Delete(ctx.UserContext(), req)
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*CategoryController).Delete")
	}

	return response.Data(ctx, http.StatusOK, "ok")
}
