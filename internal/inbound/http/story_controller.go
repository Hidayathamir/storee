package http

import (
	"net/http"
	"strconv"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/inbound/http/response"
	"github.com/Hidayathamir/storee/internal/usecase/storyusecase"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/telemetry"
	"github.com/gofiber/fiber/v2"
)

type StoryController struct {
	Cfg     *config.Config
	Usecase storyusecase.StoryUsecase
}

func NewStoryController(cfg *config.Config, usecase storyusecase.StoryUsecase) *StoryController {
	return &StoryController{
		Cfg:     cfg,
		Usecase: usecase,
	}
}

// Create godoc
//
//	@Summary		Create story
//	@Description	Creates a story from an already uploaded image. Presign the upload with POST /api/images, PUT the bytes to S3, then send the key here. The story expires after 24 hours.
//	@Tags			stories
//	@Accept			json
//	@Produce		json
//	@Param			request	body	dto.CreateStoryRequest	true	"Create Story Request"
//	@Security		SimpleApiKeyAuth
//	@Success		200	{object}	response.WebResponse[dto.StoryResponse]
//	@Router			/api/stories [post]
func (c *StoryController) Create(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	req := dto.CreateStoryRequest{}
	err := ctx.BodyParser(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*StoryController).Create")
	}

	res, err := c.Usecase.Create(ctx.UserContext(), req)
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*StoryController).Create")
	}

	return response.Data(ctx, http.StatusOK, res)
}

// List godoc
//
//	@Summary		List stories
//	@Description	Active stories of the authenticated user and the users they follow, grouped by author. Expired and deleted stories are omitted.
//	@Tags			stories
//	@Produce		json
//	@Security		SimpleApiKeyAuth
//	@Success		200	{object}	response.WebResponse[dto.StoriesResponse]
//	@Router			/api/stories [get]
func (c *StoryController) List(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	res, err := c.Usecase.List(ctx.UserContext())
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*StoryController).List")
	}

	return response.Data(ctx, http.StatusOK, res)
}

// GetByUserID godoc
//
//	@Summary		Get a user's stories
//	@Description	Active stories of one user, newest first. Expired and deleted stories are omitted.
//	@Tags			stories
//	@Produce		json
//	@Param			userId	path	int	true	"User ID"
//	@Security		SimpleApiKeyAuth
//	@Success		200	{object}	response.WebResponse[dto.UserStoriesResponse]
//	@Router			/api/stories/{userId} [get]
func (c *StoryController) GetByUserID(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	userID, err := strconv.ParseInt(ctx.Params("userId"), 10, 64)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*StoryController).GetByUserID")
	}

	req := dto.GetUserStoriesRequest{
		UserID: userID,
	}

	res, err := c.Usecase.GetByUserID(ctx.UserContext(), req)
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*StoryController).GetByUserID")
	}

	return response.Data(ctx, http.StatusOK, res)
}

// MarkSeen godoc
//
//	@Summary		Mark a story seen
//	@Description	Records the caller as a viewer of the story. Idempotent — repeating it changes nothing. A no-op for the story's author, and only active stories can be marked.
//	@Tags			stories
//	@Produce		json
//	@Param			id	path	int	true	"Story ID"
//	@Security		SimpleApiKeyAuth
//	@Success		200	{object}	response.WebResponse[string]
//	@Router			/api/stories/{id}/_seen [post]
func (c *StoryController) MarkSeen(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	storyID, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*StoryController).MarkSeen")
	}

	req := dto.MarkStorySeenRequest{
		ID: storyID,
	}
	err = c.Usecase.MarkSeen(ctx.UserContext(), req)
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*StoryController).MarkSeen")
	}
	return response.Data(ctx, http.StatusOK, "ok")
}

// GetViewers godoc
//
//	@Summary		List story viewers
//	@Description	Who has seen the story, newest view first. Only the story's author may read it.
//	@Tags			stories
//	@Produce		json
//	@Param			id		path	int		true	"Story ID"
//	@Param			limit	query	int		false	"Page size (default 20, max 100)"
//	@Param			cursor	query	string	false	"Opaque cursor from the previous page; empty for the first page"
//	@Security		SimpleApiKeyAuth
//	@Success		200	{object}	response.WebResponse[dto.StoryViewerResponseList]
//	@Router			/api/stories/{id}/viewers [get]
func (c *StoryController) GetViewers(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	storyID, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*StoryController).GetViewers")
	}

	req := dto.StoryViewersRequest{
		StoryID: storyID,
	}
	err = ctx.QueryParser(&req.Page)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*StoryController).GetViewers")
	}

	res, err := c.Usecase.GetViewers(ctx.UserContext(), req)
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*StoryController).GetViewers")
	}
	return response.Data(ctx, http.StatusOK, res)
}

// Delete godoc
//
//	@Summary		Delete story
//	@Description	Deletes one of the caller's own stories and its stored image.
//	@Tags			stories
//	@Produce		json
//	@Param			id	path	int	true	"Story ID"
//	@Security		SimpleApiKeyAuth
//	@Success		200	{object}	response.WebResponse[string]
//	@Router			/api/stories/{id} [delete]
func (c *StoryController) Delete(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	storyID, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*StoryController).Delete")
	}

	req := dto.DeleteStoryRequest{
		ID: storyID,
	}

	err = c.Usecase.Delete(ctx.UserContext(), req)
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*StoryController).Delete")
	}

	return response.Data(ctx, http.StatusOK, "ok")
}
