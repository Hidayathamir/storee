package http

import (
	"net/http"
	"strconv"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/inbound/http/response"
	"github.com/Hidayathamir/storee/internal/usecase/sellerfollowusecase"
	"github.com/Hidayathamir/storee/pkg/ctx/ctxuserauth"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/telemetry"
	"github.com/gofiber/fiber/v2"
)

type SellerFollowController struct {
	Cfg     *config.Config
	Usecase sellerfollowusecase.SellerFollowUsecase
}

func NewSellerFollowController(cfg *config.Config, usecase sellerfollowusecase.SellerFollowUsecase) *SellerFollowController {
	return &SellerFollowController{
		Cfg:     cfg,
		Usecase: usecase,
	}
}

func parseSellerFollowID(ctx *fiber.Ctx, caller string) (int64, error) {
	userID, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return 0, errkit.AddFuncName(err, caller)
	}
	return userID, nil
}

// Follow godoc
//
//	@Summary		Follow a seller
//	@Description	Follow a seller user; repeating the follow is a no-op
//	@Tags			seller-follows
//	@Security		SimpleApiKeyAuth
//	@Param			id	path		int	true	"Seller user ID"
//	@Success		200	{object}	response.WebResponse[dto.SellerFollowResponse]
//	@Router			/api/users/{id}/follow [post]
func (c *SellerFollowController) Follow(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	userAuth := ctxuserauth.Get(ctx.UserContext())

	userID, err := parseSellerFollowID(ctx, "http.(*SellerFollowController).Follow")
	if err != nil {
		return err
	}

	res, err := c.Usecase.Follow(ctx.UserContext(), dto.FollowSellerRequest{FollowerID: userAuth.ID, FollowingID: userID})
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*SellerFollowController).Follow")
	}

	return response.Data(ctx, http.StatusOK, res)
}

// Unfollow godoc
//
//	@Summary		Unfollow a seller
//	@Description	Unfollow a seller user; repeating the unfollow is a no-op
//	@Tags			seller-follows
//	@Security		SimpleApiKeyAuth
//	@Param			id	path		int	true	"Seller user ID"
//	@Success		200	{object}	response.WebResponse[string]
//	@Router			/api/users/{id}/follow [delete]
func (c *SellerFollowController) Unfollow(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	userAuth := ctxuserauth.Get(ctx.UserContext())

	userID, err := parseSellerFollowID(ctx, "http.(*SellerFollowController).Unfollow")
	if err != nil {
		return err
	}

	if err := c.Usecase.Unfollow(ctx.UserContext(), dto.UnfollowSellerRequest{FollowerID: userAuth.ID, FollowingID: userID}); err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*SellerFollowController).Unfollow")
	}

	return response.Data(ctx, http.StatusOK, "ok")
}

// ListFollowers godoc
//
//	@Summary		List seller followers
//	@Description	List followers of a seller user, newest first, cursor paginated
//	@Tags			seller-follows
//	@Param			id		path		int		true	"Seller user ID"
//	@Param			cursor	query		string	false	"Cursor"
//	@Param			limit	query		int		false	"Limit"
//	@Success		200		{object}	response.WebResponse[dto.ListSellerFollowersResponse]
//	@Router			/api/users/{id}/followers [get]
func (c *SellerFollowController) ListFollowers(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	userID, err := parseSellerFollowID(ctx, "http.(*SellerFollowController).ListFollowers")
	if err != nil {
		return err
	}

	req := dto.ListSellerFollowsRequest{UserID: userID, Cursor: ctx.Query("cursor"), Limit: ctx.QueryInt("limit", 0)}

	res, err := c.Usecase.ListFollowers(ctx.UserContext(), req)
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*SellerFollowController).ListFollowers")
	}

	return response.Data(ctx, http.StatusOK, res)
}

// ListFollowing godoc
//
//	@Summary		List followed sellers
//	@Description	List sellers a user follows, newest first, cursor paginated
//	@Tags			seller-follows
//	@Param			id		path		int		true	"User ID"
//	@Param			cursor	query		string	false	"Cursor"
//	@Param			limit	query		int		false	"Limit"
//	@Success		200		{object}	response.WebResponse[dto.ListSellerFollowingResponse]
//	@Router			/api/users/{id}/following [get]
func (c *SellerFollowController) ListFollowing(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	userID, err := parseSellerFollowID(ctx, "http.(*SellerFollowController).ListFollowing")
	if err != nil {
		return err
	}

	req := dto.ListSellerFollowsRequest{UserID: userID, Cursor: ctx.Query("cursor"), Limit: ctx.QueryInt("limit", 0)}

	res, err := c.Usecase.ListFollowing(ctx.UserContext(), req)
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*SellerFollowController).ListFollowing")
	}

	return response.Data(ctx, http.StatusOK, res)
}

// GetStatus godoc
//
//	@Summary		Get seller follow status
//	@Description	Report whether the current user follows a seller
//	@Tags			seller-follows
//	@Security		SimpleApiKeyAuth
//	@Param			id	path		int	true	"Seller user ID"
//	@Success		200	{object}	response.WebResponse[dto.SellerFollowStatusResponse]
//	@Router			/api/users/{id}/follow/status [get]
func (c *SellerFollowController) GetStatus(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	userAuth := ctxuserauth.Get(ctx.UserContext())

	userID, err := parseSellerFollowID(ctx, "http.(*SellerFollowController).GetStatus")
	if err != nil {
		return err
	}

	res, err := c.Usecase.GetStatus(ctx.UserContext(), dto.GetSellerFollowStatusRequest{FollowerID: userAuth.ID, FollowingID: userID})
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*SellerFollowController).GetStatus")
	}

	return response.Data(ctx, http.StatusOK, res)
}
