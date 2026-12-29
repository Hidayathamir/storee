package http

import (
	"net/http"
	"strconv"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/inbound/http/response"
	"github.com/Hidayathamir/storee/internal/usecase/productsearchusecase"
	"github.com/Hidayathamir/storee/pkg/ctx/ctxuserauth"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/telemetry"
	"github.com/gofiber/fiber/v2"
)

type ProductSearchController struct {
	Cfg     *config.Config
	Usecase productsearchusecase.ProductSearchUsecase
}

func NewProductSearchController(cfg *config.Config, usecase productsearchusecase.ProductSearchUsecase) *ProductSearchController {
	return &ProductSearchController{
		Cfg:     cfg,
		Usecase: usecase,
	}
}

// Search godoc
//
//	@Summary		Search products
//	@Description	Full-text product search via Elasticsearch; guests see active only
//	@Tags			products
//	@Param			q			query		string	false	"Search text"
//	@Param			category_id	query		int		false	"Category ID filter"
//	@Param			seller_id	query		int		false	"Seller ID filter"
//	@Param			min_price	query		int		false	"Minimum price (minor units)"
//	@Param			max_price	query		int		false	"Maximum price (minor units)"
//	@Param			min_rating	query		number	false	"Minimum average rating (0-5)"
//	@Param			in_stock	query		bool	false	"In-stock only"
//	@Param			sort		query		string	false	"relevance|price_asc|price_desc|newest|rating"
//	@Param			limit		query		int		false	"Page size (default 20, max 100)"
//	@Param			offset		query		int		false	"Result offset"
//	@Success		200			{object}	response.WebResponse[dto.SearchProductsResponse]
//	@Router			/api/products/_search [get]
func (c *ProductSearchController) Search(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	req := dto.SearchProductsRequest{
		Query: ctx.Query("q"),
		Sort:  ctx.Query("sort"),
	}

	if raw := ctx.Query("in_stock"); raw != "" {
		inStock, perr := strconv.ParseBool(raw)
		if perr != nil {
			perr = errkit.SetCode(perr, http.StatusBadRequest)
			logkit.Logger.WithContext(ctx.UserContext()).WithError(perr).Error()
			return errkit.AddFuncName(perr, "http.(*ProductSearchController).Search")
		}
		req.InStock = inStock
	}

	var err error
	if req.CategoryID, err = queryInt64(ctx, "category_id"); err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*ProductSearchController).Search")
	}
	if req.SellerID, err = queryInt64(ctx, "seller_id"); err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*ProductSearchController).Search")
	}
	if req.MinPrice, err = queryInt64(ctx, "min_price"); err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*ProductSearchController).Search")
	}
	if req.MaxPrice, err = queryInt64(ctx, "max_price"); err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*ProductSearchController).Search")
	}
	if raw := ctx.Query("min_rating"); raw != "" {
		rating, perr := strconv.ParseFloat(raw, 64)
		if perr != nil {
			perr = errkit.SetCode(perr, http.StatusBadRequest)
			logkit.Logger.WithContext(ctx.UserContext()).WithError(perr).Error()
			return errkit.AddFuncName(perr, "http.(*ProductSearchController).Search")
		}
		req.MinRating = &rating
	}
	if raw := ctx.Query("limit"); raw != "" {
		limit, perr := strconv.Atoi(raw)
		if perr != nil {
			perr = errkit.SetCode(perr, http.StatusBadRequest)
			logkit.Logger.WithContext(ctx.UserContext()).WithError(perr).Error()
			return errkit.AddFuncName(perr, "http.(*ProductSearchController).Search")
		}
		req.Limit = limit
	}
	if raw := ctx.Query("offset"); raw != "" {
		offset, perr := strconv.Atoi(raw)
		if perr != nil {
			perr = errkit.SetCode(perr, http.StatusBadRequest)
			logkit.Logger.WithContext(ctx.UserContext()).WithError(perr).Error()
			return errkit.AddFuncName(perr, "http.(*ProductSearchController).Search")
		}
		req.Offset = offset
	}

	req.IsOwner = req.SellerID != nil && ctxuserauth.Actor(ctx.UserContext()).Manages(req.SellerID)

	res, err := c.Usecase.Search(ctx.UserContext(), req)
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*ProductSearchController).Search")
	}

	return response.Data(ctx, http.StatusOK, res)
}

func queryInt64(ctx *fiber.Ctx, name string) (*int64, error) {
	raw := ctx.Query(name)
	if raw == "" {
		return nil, nil
	}
	value, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return nil, err
	}
	return &value, nil
}

// Reindex godoc
//
//	@Summary		Reindex products
//	@Description	Rebuilds the Elasticsearch product index from the database
//	@Tags			products
//	@Security		SimpleApiKeyAuth
//	@Success		200	{object}	response.WebResponse[dto.ReindexProductsResponse]
//	@Router			/api/products/_reindex [post]
func (c *ProductSearchController) Reindex(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	res, err := c.Usecase.Reindex(ctx.UserContext())
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*ProductSearchController).Reindex")
	}

	return response.Data(ctx, http.StatusOK, res)
}

// RecordView godoc
//
//	@Summary	Remember that the user opened a product
//	@Tags		products
//	@Security	SimpleApiKeyAuth
//	@Param		id	path		int	true	"Product ID"
//	@Success	200	{object}	response.WebResponse[string]
//	@Router		/api/products/{id}/views [post]
func (c *ProductSearchController) RecordView(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	const site = "http.(*ProductSearchController).RecordView"
	productID, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		return errkit.AddFuncName(errkit.SetCode(err, http.StatusBadRequest), site)
	}
	req := dto.ViewProductRequest{UserID: ctxuserauth.Get(ctx.UserContext()).ID, ProductID: productID}
	if err := c.Usecase.RecordView(ctx.UserContext(), req); err != nil {
		return errkit.AddFuncName(err, site)
	}
	return response.Data(ctx, http.StatusOK, "ok")
}

// ListViewed godoc
//
//	@Summary	List the products that the user opened, newest first
//	@Tags		products
//	@Security	SimpleApiKeyAuth
//	@Param		limit	query		int	false	"1 to 50, default 12"
//	@Success	200		{object}	response.WebResponse[dto.ProductPicksResponse]
//	@Router		/api/products/_viewed [get]
func (c *ProductSearchController) ListViewed(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	const site = "http.(*ProductSearchController).ListViewed"
	req := dto.ListViewedProductsRequest{UserID: ctxuserauth.Get(ctx.UserContext()).ID, Limit: ctx.QueryInt("limit")}
	res, err := c.Usecase.ListViewed(ctx.UserContext(), req)
	if err != nil {
		return errkit.AddFuncName(err, site)
	}
	return response.Data(ctx, http.StatusOK, res)
}

// Recommend godoc
//
//	@Summary		Recommend products
//	@Description	With product_id: products like this one. Without: products for the user, or best sellers for a guest.
//	@Tags			products
//	@Param			product_id	query		int	false	"Product ID"
//	@Param			limit		query		int	false	"1 to 50, default 12"
//	@Success		200			{object}	response.WebResponse[dto.ProductPicksResponse]
//	@Router			/api/products/_recommended [get]
func (c *ProductSearchController) Recommend(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	const site = "http.(*ProductSearchController).Recommend"
	productID, err := queryInt64(ctx, "product_id")
	if err != nil {
		return errkit.AddFuncName(errkit.SetCode(err, http.StatusBadRequest), site)
	}
	req := dto.RecommendProductsRequest{UserID: ctxuserauth.Actor(ctx.UserContext()).UserID, ProductID: productID, Limit: ctx.QueryInt("limit")}
	res, err := c.Usecase.Recommend(ctx.UserContext(), req)
	if err != nil {
		return errkit.AddFuncName(err, site)
	}
	return response.Data(ctx, http.StatusOK, res)
}
