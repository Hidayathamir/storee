package http

import (
	"net/http"
	"strconv"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/inbound/http/response"
	"github.com/Hidayathamir/storee/internal/usecase/productreviewusecase"
	"github.com/Hidayathamir/storee/pkg/ctx/ctxuserauth"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/telemetry"
	"github.com/gofiber/fiber/v2"
)

type ProductReviewController struct {
	Cfg     *config.Config
	Usecase productreviewusecase.ProductReviewUsecase
}

func NewProductReviewController(cfg *config.Config, usecase productreviewusecase.ProductReviewUsecase) *ProductReviewController {
	return &ProductReviewController{
		Cfg:     cfg,
		Usecase: usecase,
	}
}

func parseProductReviewIDs(ctx *fiber.Ctx, caller string) (productID int64, reviewID int64, err error) {
	productID, err = strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return 0, 0, errkit.AddFuncName(err, caller)
	}
	if reviewParam := ctx.Params("review_id"); reviewParam != "" {
		reviewID, err = strconv.ParseInt(reviewParam, 10, 64)
		if err != nil {
			err = errkit.SetCode(err, http.StatusBadRequest)
			logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
			return 0, 0, errkit.AddFuncName(err, caller)
		}
	}
	return productID, reviewID, nil
}

// Create godoc
//
//	@Summary		Create product review
//	@Description	Create a review for a product the buyer completed purchasing
//	@Tags			product-reviews
//	@Security		SimpleApiKeyAuth
//	@Param			id		path		int								true	"Product ID"
//	@Param			request	body		dto.CreateProductReviewRequest	true	"Create Product Review Request"
//	@Success		200		{object}	response.WebResponse[dto.ProductReviewResponse]
//	@Router			/api/products/{id}/reviews [post]
func (c *ProductReviewController) Create(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	userAuth := ctxuserauth.Get(ctx.UserContext())

	productID, _, err := parseProductReviewIDs(ctx, "http.(*ProductReviewController).Create")
	if err != nil {
		return err
	}

	req := dto.CreateProductReviewRequest{ProductID: productID, UserID: userAuth.ID}
	if err := ctx.BodyParser(&req); err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*ProductReviewController).Create")
	}
	req.ProductID = productID
	req.UserID = userAuth.ID

	res, err := c.Usecase.Create(ctx.UserContext(), req)
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*ProductReviewController).Create")
	}

	return response.Data(ctx, http.StatusOK, res)
}

// Update godoc
//
//	@Summary		Update product review
//	@Description	Update the current user's review of a product
//	@Tags			product-reviews
//	@Security		SimpleApiKeyAuth
//	@Param			id			path		int								true	"Product ID"
//	@Param			review_id	path		int								true	"Review ID"
//	@Param			request		body		dto.UpdateProductReviewRequest	true	"Update Product Review Request"
//	@Success		200			{object}	response.WebResponse[dto.ProductReviewResponse]
//	@Router			/api/products/{id}/reviews/{review_id} [put]
func (c *ProductReviewController) Update(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	userAuth := ctxuserauth.Get(ctx.UserContext())

	productID, reviewID, err := parseProductReviewIDs(ctx, "http.(*ProductReviewController).Update")
	if err != nil {
		return err
	}

	req := dto.UpdateProductReviewRequest{ID: reviewID, ProductID: productID, UserID: userAuth.ID}
	if err := ctx.BodyParser(&req); err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*ProductReviewController).Update")
	}
	req.ID = reviewID
	req.ProductID = productID
	req.UserID = userAuth.ID

	res, err := c.Usecase.Update(ctx.UserContext(), req)
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*ProductReviewController).Update")
	}

	return response.Data(ctx, http.StatusOK, res)
}

// Delete godoc
//
//	@Summary		Delete product review
//	@Description	Delete the current user's review of a product; an admin deletes any review
//	@Tags			product-reviews
//	@Security		SimpleApiKeyAuth
//	@Param			id			path		int	true	"Product ID"
//	@Param			review_id	path		int	true	"Review ID"
//	@Success		200			{object}	response.WebResponse[dto.ProductReviewResponse]
//	@Router			/api/products/{id}/reviews/{review_id} [delete]
func (c *ProductReviewController) Delete(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	productID, reviewID, err := parseProductReviewIDs(ctx, "http.(*ProductReviewController).Delete")
	if err != nil {
		return err
	}

	req := dto.DeleteProductReviewRequest{ID: reviewID, ProductID: productID, Actor: ctxuserauth.Actor(ctx.UserContext())}

	if err := c.Usecase.Delete(ctx.UserContext(), req); err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*ProductReviewController).Delete")
	}

	return response.Data(ctx, http.StatusOK, "ok")
}

// ListByProduct godoc
//
//	@Summary		List product reviews
//	@Description	List reviews of one product, newest first, cursor paginated
//	@Tags			product-reviews
//	@Param			id			path		int		true	"Product ID"
//	@Param			rating		query		int		false	"Only reviews with this many stars (1 to 5)"
//	@Param			with_photos	query		bool	false	"Only reviews with photos"
//	@Param			cursor		query		string	false	"Cursor"
//	@Param			limit		query		int		false	"Limit"
//	@Success		200			{object}	response.WebResponse[dto.ListProductReviewsResponse]
//	@Router			/api/products/{id}/reviews [get]
func (c *ProductReviewController) ListByProduct(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	productID, _, err := parseProductReviewIDs(ctx, "http.(*ProductReviewController).ListByProduct")
	if err != nil {
		return err
	}

	req := dto.ListProductReviewsRequest{
		ProductID:  productID,
		Rating:     ctx.QueryInt("rating", 0),
		WithPhotos: ctx.QueryBool("with_photos", false),
		Cursor:     ctx.Query("cursor"),
		Limit:      ctx.QueryInt("limit", 0),
		Actor:      ctxuserauth.Actor(ctx.UserContext()),
	}

	res, err := c.Usecase.ListByProduct(ctx.UserContext(), req)
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*ProductReviewController).ListByProduct")
	}

	return response.Data(ctx, http.StatusOK, res)
}

// GetSummary godoc
//
//	@Summary		Get product review summary
//	@Description	Get average rating and review count for one product
//	@Tags			product-reviews
//	@Param			id	path		int	true	"Product ID"
//	@Success		200	{object}	response.WebResponse[dto.ProductReviewSummaryResponse]
//	@Router			/api/products/{id}/reviews/summary [get]
func (c *ProductReviewController) GetSummary(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	productID, _, err := parseProductReviewIDs(ctx, "http.(*ProductReviewController).GetSummary")
	if err != nil {
		return err
	}

	res, err := c.Usecase.GetSummary(ctx.UserContext(), dto.GetProductReviewSummaryRequest{ProductID: productID, Actor: ctxuserauth.Actor(ctx.UserContext())})
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*ProductReviewController).GetSummary")
	}

	return response.Data(ctx, http.StatusOK, res)
}

// AddPhoto godoc
//
//	@Summary		Add a review photo
//	@Description	Add one photo (multipart field: file) to the current user's review; a review can have 5 photos
//	@Tags			product-reviews
//	@Security		SimpleApiKeyAuth
//	@Accept			multipart/form-data
//	@Param			id			path		int		true	"Product ID"
//	@Param			review_id	path		int		true	"Review ID"
//	@Param			file		formData	file	true	"JPEG, PNG, WebP or GIF, up to 10 MB"
//	@Success		200			{object}	response.WebResponse[dto.ProductReviewResponse]
//	@Router			/api/products/{id}/reviews/{review_id}/photos [post]
func (c *ProductReviewController) AddPhoto(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	userAuth := ctxuserauth.Get(ctx.UserContext())
	productID, reviewID, err := parseProductReviewIDs(ctx, "http.(*ProductReviewController).AddPhoto")
	if err != nil {
		return err
	}
	data, err := readFormFile(ctx)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*ProductReviewController).AddPhoto")
	}
	req := dto.AddReviewPhotoRequest{ReviewID: reviewID, ProductID: productID, UserID: userAuth.ID, Data: data}
	res, err := c.Usecase.AddPhoto(ctx.UserContext(), req)
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*ProductReviewController).AddPhoto")
	}

	return response.Data(ctx, http.StatusOK, res)
}

// DeletePhoto godoc
//
//	@Summary		Delete a review photo
//	@Description	Delete one photo of the current user's review
//	@Tags			product-reviews
//	@Security		SimpleApiKeyAuth
//	@Param			id			path		int	true	"Product ID"
//	@Param			review_id	path		int	true	"Review ID"
//	@Param			photo_id	path		int	true	"Photo ID"
//	@Success		200			{object}	response.WebResponse[dto.ProductReviewResponse]
//	@Router			/api/products/{id}/reviews/{review_id}/photos/{photo_id} [delete]
func (c *ProductReviewController) DeletePhoto(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	userAuth := ctxuserauth.Get(ctx.UserContext())
	productID, reviewID, err := parseProductReviewIDs(ctx, "http.(*ProductReviewController).DeletePhoto")
	if err != nil {
		return err
	}
	photoID, err := strconv.ParseInt(ctx.Params("photo_id"), 10, 64)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*ProductReviewController).DeletePhoto")
	}
	req := dto.DeleteReviewPhotoRequest{ID: photoID, ReviewID: reviewID, ProductID: productID, UserID: userAuth.ID}
	res, err := c.Usecase.DeletePhoto(ctx.UserContext(), req)
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*ProductReviewController).DeletePhoto")
	}

	return response.Data(ctx, http.StatusOK, res)
}

// Reply godoc
//
//	@Summary		Reply to a review
//	@Description	The seller of the product answers a review; a new reply replaces the old one
//	@Tags			product-reviews
//	@Security		SimpleApiKeyAuth
//	@Param			id			path		int							true	"Product ID"
//	@Param			review_id	path		int							true	"Review ID"
//	@Param			request		body		dto.ReplyToReviewRequest	true	"Reply"
//	@Success		200			{object}	response.WebResponse[dto.ProductReviewResponse]
//	@Router			/api/products/{id}/reviews/{review_id}/reply [put]
func (c *ProductReviewController) Reply(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	userAuth := ctxuserauth.Get(ctx.UserContext())
	productID, reviewID, err := parseProductReviewIDs(ctx, "http.(*ProductReviewController).Reply")
	if err != nil {
		return err
	}
	req := dto.ReplyToReviewRequest{}
	err = ctx.BodyParser(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*ProductReviewController).Reply")
	}
	req.ReviewID, req.ProductID, req.UserID = reviewID, productID, userAuth.ID
	res, err := c.Usecase.Reply(ctx.UserContext(), req)
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*ProductReviewController).Reply")
	}

	return response.Data(ctx, http.StatusOK, res)
}

// ListBySeller godoc
//
//	@Summary		List the reviews of my shop
//	@Description	Reviews of all products of the current user, newest first, cursor paginated
//	@Tags			product-reviews
//	@Security		SimpleApiKeyAuth
//	@Param			unanswered	query		bool	false	"Only reviews without a reply"
//	@Param			cursor		query		string	false	"Cursor"
//	@Param			limit		query		int		false	"Limit"
//	@Success		200			{object}	response.WebResponse[dto.ListProductReviewsResponse]
//	@Router			/api/products/_reviews [get]
func (c *ProductReviewController) ListBySeller(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	req := dto.ListSellerReviewsRequest{
		SellerID:   ctxuserauth.Get(ctx.UserContext()).ID,
		Unanswered: ctx.QueryBool("unanswered"),
		Cursor:     ctx.Query("cursor"),
		Limit:      ctx.QueryInt("limit", 0),
	}
	res, err := c.Usecase.ListBySeller(ctx.UserContext(), req)
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*ProductReviewController).ListBySeller")
	}

	return response.Data(ctx, http.StatusOK, res)
}

// GetMine godoc
//
//	@Summary		Get my review of a product
//	@Description	The current user's own review, or null, and if the current user can write one
//	@Tags			product-reviews
//	@Security		SimpleApiKeyAuth
//	@Param			id	path		int	true	"Product ID"
//	@Success		200	{object}	response.WebResponse[dto.MyReviewResponse]
//	@Router			/api/products/{id}/reviews/_mine [get]
func (c *ProductReviewController) GetMine(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	productID, _, err := parseProductReviewIDs(ctx, "http.(*ProductReviewController).GetMine")
	if err != nil {
		return err
	}

	req := dto.GetMyReviewRequest{ProductID: productID, UserID: ctxuserauth.Get(ctx.UserContext()).ID}
	res, err := c.Usecase.GetMine(ctx.UserContext(), req)
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*ProductReviewController).GetMine")
	}

	return response.Data(ctx, http.StatusOK, res)
}
