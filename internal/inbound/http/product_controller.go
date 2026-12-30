package http

import (
	"bytes"
	"io"
	"net/http"
	"strconv"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/inbound/http/response"
	"github.com/Hidayathamir/storee/internal/usecase/productusecase"
	"github.com/Hidayathamir/storee/pkg/ctx/ctxuserauth"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/telemetry"
	"github.com/gofiber/fiber/v2"
)

type ProductController struct {
	Cfg     *config.Config
	Usecase productusecase.ProductUsecase
}

func NewProductController(cfg *config.Config, usecase productusecase.ProductUsecase) *ProductController {
	return &ProductController{
		Cfg:     cfg,
		Usecase: usecase,
	}
}

// Create godoc
//
//	@Summary		Create product
//	@Description	Create a product in a category, optionally with image URLs
//	@Tags			products
//	@Security		SimpleApiKeyAuth
//	@Param			request	body		dto.CreateProductRequest	true	"Create Product Request"
//	@Success		200		{object}	response.WebResponse[dto.ProductResponse]
//	@Router			/api/products [post]
func (c *ProductController) Create(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	req := dto.CreateProductRequest{}
	err := ctx.BodyParser(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*ProductController).Create")
	}

	// The reason the seller comes from the session is because a body-supplied seller_id would let anyone publish as another seller.
	if userAuth := ctxuserauth.Get(ctx.UserContext()); userAuth != nil {
		req.SellerID = userAuth.ID
	}

	res, err := c.Usecase.Create(ctx.UserContext(), req)
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*ProductController).Create")
	}

	return response.Data(ctx, http.StatusOK, res)
}

// List godoc
//
//	@Summary		List products
//	@Description	List products with cursor pagination; guests see active only
//	@Tags			products
//	@Param			category_id	query		int		false	"Category ID filter"
//	@Param			seller_id	query		int		false	"Seller ID filter"
//	@Param			status		query		string	false	"Status filter (draft or active)"
//	@Param			on_sale		query		bool	false	"Only products in a flash sale that runs now"
//	@Param			cursor		query		string	false	"Cursor from previous page"
//	@Param			limit		query		int		false	"Page size (default 20, max 100)"
//	@Success		200			{object}	response.WebResponse[dto.ListProductsResponse]
//	@Router			/api/products [get]
func (c *ProductController) List(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	req := dto.ListProductsRequest{
		Status: ctx.Query("status"),
		OnSale: ctx.QueryBool("on_sale"),
		Cursor: ctx.Query("cursor"),
	}

	if raw := ctx.Query("category_id"); raw != "" {
		categoryID, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			err = errkit.SetCode(err, http.StatusBadRequest)
			logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
			return errkit.AddFuncName(err, "http.(*ProductController).List")
		}
		req.CategoryID = &categoryID
	}

	if raw := ctx.Query("seller_id"); raw != "" {
		sellerID, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			err = errkit.SetCode(err, http.StatusBadRequest)
			logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
			return errkit.AddFuncName(err, "http.(*ProductController).List")
		}
		req.SellerID = &sellerID
	}

	if raw := ctx.Query("limit"); raw != "" {
		limit, err := strconv.Atoi(raw)
		if err != nil {
			err = errkit.SetCode(err, http.StatusBadRequest)
			logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
			return errkit.AddFuncName(err, "http.(*ProductController).List")
		}
		req.Limit = limit
	}

	// The reason drafts need the seller filter is because only that filter limits the page to products the caller manages.
	req.IsOwner = req.SellerID != nil && ctxuserauth.Actor(ctx.UserContext()).Manages(req.SellerID)

	res, err := c.Usecase.List(ctx.UserContext(), req)
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*ProductController).List")
	}

	return response.Data(ctx, http.StatusOK, res)
}

// GetByID godoc
//
//	@Summary		Get product
//	@Description	Get one product by ID; drafts are owner-only
//	@Tags			products
//	@Param			id	path		int	true	"Product ID"
//	@Success		200	{object}	response.WebResponse[dto.ProductResponse]
//	@Router			/api/products/{id} [get]
func (c *ProductController) GetByID(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	id, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*ProductController).GetByID")
	}

	req := dto.GetProductRequest{
		ID:    id,
		Actor: ctxuserauth.Actor(ctx.UserContext()),
	}

	res, err := c.Usecase.GetByID(ctx.UserContext(), req)
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*ProductController).GetByID")
	}

	return response.Data(ctx, http.StatusOK, res)
}

// Update godoc
//
//	@Summary		Update product
//	@Description	Update a product; omitted images keep the current gallery
//	@Tags			products
//	@Security		SimpleApiKeyAuth
//	@Param			id		path		int							true	"Product ID"
//	@Param			request	body		dto.UpdateProductRequest	true	"Update Product Request"
//	@Success		200		{object}	response.WebResponse[dto.ProductResponse]
//	@Router			/api/products/{id} [put]
func (c *ProductController) Update(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	id, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*ProductController).Update")
	}

	req := dto.UpdateProductRequest{}
	err = ctx.BodyParser(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*ProductController).Update")
	}

	req.ID = id
	req.Actor = ctxuserauth.Actor(ctx.UserContext())

	res, err := c.Usecase.Update(ctx.UserContext(), req)
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*ProductController).Update")
	}

	return response.Data(ctx, http.StatusOK, res)
}

// Delete godoc
//
//	@Summary		Delete product
//	@Description	Soft-delete a product
//	@Tags			products
//	@Security		SimpleApiKeyAuth
//	@Param			id	path		int	true	"Product ID"
//	@Success		200	{object}	response.WebResponse[string]
//	@Router			/api/products/{id} [delete]
func (c *ProductController) Delete(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	id, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*ProductController).Delete")
	}

	req := dto.DeleteProductRequest{
		Actor: ctxuserauth.Actor(ctx.UserContext()),
		ID:    id,
	}

	err = c.Usecase.Delete(ctx.UserContext(), req)
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*ProductController).Delete")
	}

	return response.Data(ctx, http.StatusOK, "ok")
}

// UploadImage godoc
//
//	@Summary		Upload product image
//	@Description	Upload one image file (multipart field: file) to the storage bucket
//	@Tags			products
//	@Security		SimpleApiKeyAuth
//	@Accept			multipart/form-data
//	@Param			id		path		int		true	"Product ID"
//	@Param			file	formData	file	true	"Image file"
//	@Success		200		{object}	response.WebResponse[dto.ProductResponse]
//	@Router			/api/products/{id}/images [post]
func (c *ProductController) UploadImage(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	id, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*ProductController).UploadImage")
	}

	fileHeader, err := ctx.FormFile("file")
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*ProductController).UploadImage")
	}

	file, err := fileHeader.Open()
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*ProductController).UploadImage")
	}
	defer func() { _ = file.Close() }()

	data, readErr := io.ReadAll(file)
	if readErr != nil {
		readErr = errkit.SetCode(readErr, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(readErr).Error()
		return errkit.AddFuncName(readErr, "http.(*ProductController).UploadImage")
	}
	contentType := http.DetectContentType(data)
	body := io.Reader(bytes.NewReader(data))

	req := dto.UploadProductImageRequest{
		Actor:       ctxuserauth.Actor(ctx.UserContext()),
		ProductID:   id,
		Filename:    fileHeader.Filename,
		ContentType: contentType,
		Size:        fileHeader.Size,
		Body:        body,
	}

	res, err := c.Usecase.UploadImage(ctx.UserContext(), req)
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*ProductController).UploadImage")
	}

	return response.Data(ctx, http.StatusOK, res)
}

// DeleteImage godoc
//
//	@Summary		Delete product image
//	@Description	Delete one gallery image of a product owned by the current seller, by image_id or image_url
//	@Tags			products
//	@Security		SimpleApiKeyAuth
//	@Param			id		path		int								true	"Product ID"
//	@Param			request	body		dto.DeleteProductImageRequest	true	"Delete Image Request"
//	@Success		200		{object}	response.WebResponse[dto.ProductResponse]
//	@Router			/api/products/{id}/images [delete]
func (c *ProductController) DeleteImage(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	id, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*ProductController).DeleteImage")
	}

	req := dto.DeleteProductImageRequest{
		ProductID: id,
		Actor:     ctxuserauth.Actor(ctx.UserContext()),
	}
	if raw := ctx.Query("image_id"); raw != "" {
		imageID, qerr := strconv.ParseInt(raw, 10, 64)
		if qerr != nil {
			qerr = errkit.SetCode(qerr, http.StatusBadRequest)
			logkit.Logger.WithContext(ctx.UserContext()).WithError(qerr).Error()
			return errkit.AddFuncName(qerr, "http.(*ProductController).DeleteImage")
		}
		req.ImageID = imageID
		req.Selector = dto.DeleteProductImageByID
	} else if raw := ctx.Query("image_url"); raw != "" {
		req.ImageURL = raw
		req.Selector = dto.DeleteProductImageByURL
	} else {
		body := struct {
			ImageID  int64  `json:"image_id"`
			ImageURL string `json:"image_url"`
		}{}
		if berr := ctx.BodyParser(&body); berr == nil {
			if body.ImageID != 0 {
				req.ImageID = body.ImageID
				req.Selector = dto.DeleteProductImageByID
			} else if body.ImageURL != "" {
				req.ImageURL = body.ImageURL
				req.Selector = dto.DeleteProductImageByURL
			}
		}
	}

	res, err := c.Usecase.DeleteImage(ctx.UserContext(), req)
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*ProductController).DeleteImage")
	}

	return response.Data(ctx, http.StatusOK, res)
}
