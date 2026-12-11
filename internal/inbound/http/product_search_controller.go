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
//	@Param			limit		query		int		false	"Page size (default 20, max 100)"
//	@Param			offset		query		int		false	"Result offset"
//	@Success		200			{object}	response.WebResponse[dto.SearchProductsResponse]
//	@Router			/api/products/_search [get]
func (c *ProductSearchController) Search(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	req := dto.SearchProductsRequest{
		Query:   ctx.Query("q"),
		IsOwner: ctxuserauth.Get(ctx.UserContext()) != nil,
	}

	if raw := ctx.Query("category_id"); raw != "" {
		categoryID, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			err = errkit.SetCode(err, http.StatusBadRequest)
			logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
			return errkit.AddFuncName(err, "http.(*ProductSearchController).Search")
		}
		req.CategoryID = &categoryID
	}

	if raw := ctx.Query("limit"); raw != "" {
		limit, err := strconv.Atoi(raw)
		if err != nil {
			err = errkit.SetCode(err, http.StatusBadRequest)
			logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
			return errkit.AddFuncName(err, "http.(*ProductSearchController).Search")
		}
		req.Limit = limit
	}

	if raw := ctx.Query("offset"); raw != "" {
		offset, err := strconv.Atoi(raw)
		if err != nil {
			err = errkit.SetCode(err, http.StatusBadRequest)
			logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
			return errkit.AddFuncName(err, "http.(*ProductSearchController).Search")
		}
		req.Offset = offset
	}

	res, err := c.Usecase.Search(ctx.UserContext(), req)
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*ProductSearchController).Search")
	}

	return response.Data(ctx, http.StatusOK, res)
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
