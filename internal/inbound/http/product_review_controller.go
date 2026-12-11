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
//	@Description	Delete the current user's review of a product
//	@Tags			product-reviews
//	@Security		SimpleApiKeyAuth
//	@Param			id			path		int	true	"Product ID"
//	@Param			review_id	path		int	true	"Review ID"
//	@Success		200			{object}	response.WebResponse[dto.ProductReviewResponse]
//	@Router			/api/products/{id}/reviews/{review_id} [delete]
func (c *ProductReviewController) Delete(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	userAuth := ctxuserauth.Get(ctx.UserContext())

	productID, reviewID, err := parseProductReviewIDs(ctx, "http.(*ProductReviewController).Delete")
	if err != nil {
		return err
	}

	req := dto.DeleteProductReviewRequest{ID: reviewID, ProductID: productID, UserID: userAuth.ID}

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
//	@Param			id		path		int		true	"Product ID"
//	@Param			cursor	query		string	false	"Cursor"
//	@Param			limit	query		int		false	"Limit"
//	@Success		200		{object}	response.WebResponse[dto.ListProductReviewsResponse]
//	@Router			/api/products/{id}/reviews [get]
func (c *ProductReviewController) ListByProduct(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	productID, _, err := parseProductReviewIDs(ctx, "http.(*ProductReviewController).ListByProduct")
	if err != nil {
		return err
	}

	req := dto.ListProductReviewsRequest{
		ProductID: productID,
		Cursor:    ctx.Query("cursor"),
		Limit:     ctx.QueryInt("limit", 0),
		IsOwner:   ctxuserauth.Get(ctx.UserContext()) != nil,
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

	res, err := c.Usecase.GetSummary(ctx.UserContext(), dto.GetProductReviewSummaryRequest{ProductID: productID, IsOwner: ctxuserauth.Get(ctx.UserContext()) != nil})
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*ProductReviewController).GetSummary")
	}

	return response.Data(ctx, http.StatusOK, res)
}
