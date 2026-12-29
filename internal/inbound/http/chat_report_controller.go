package http

import (
	"net/http"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/inbound/http/response"
	"github.com/Hidayathamir/storee/internal/usecase/chatusecase"
	"github.com/Hidayathamir/storee/pkg/ctx/ctxuserauth"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/telemetry"
	"github.com/gofiber/fiber/v2"
)

type ChatReportController struct {
	Cfg     *config.Config
	Usecase chatusecase.ChatReportUsecase
}

func NewChatReportController(cfg *config.Config, usecase chatusecase.ChatReportUsecase) *ChatReportController {
	return &ChatReportController{
		Cfg:     cfg,
		Usecase: usecase,
	}
}

// Create godoc
//
//	@Summary		Report a chat partner
//	@Description	Report the messages of the chat partner to the admins. The admins then see the last 50 messages of the chat.
//	@Tags			chat
//	@Security		SimpleApiKeyAuth
//	@Param			userId	path		int							true	"User ID of the chat partner"
//	@Param			request	body		dto.CreateChatReportRequest	true	"Create Chat Report Request"
//	@Success		200		{object}	response.WebResponse[dto.ChatReportResponse]
//	@Router			/api/chats/{userId}/reports [post]
func (c *ChatReportController) Create(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	userAuth := ctxuserauth.Get(ctx.UserContext())
	peerID, err := parseChatID(ctx, "userId", "http.(*ChatReportController).Create")
	if err != nil {
		return err
	}
	req := dto.CreateChatReportRequest{}
	if err := ctx.BodyParser(&req); err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*ChatReportController).Create")
	}
	req.UserID, req.PeerID = userAuth.ID, peerID
	res, err := c.Usecase.Create(ctx.UserContext(), req)
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*ChatReportController).Create")
	}

	return response.Data(ctx, http.StatusOK, res)
}

// List godoc
//
//	@Summary		List chat reports
//	@Description	List open or resolved reports, newest first. Admins only; reports about a chat of the admin are left out.
//	@Tags			chat
//	@Security		SimpleApiKeyAuth
//	@Param			resolved	query		bool	false	"List the resolved reports"
//	@Param			before_id	query		int		false	"Id of the last report of the previous page"
//	@Param			limit		query		int		false	"Limit"
//	@Success		200			{object}	response.WebResponse[dto.ListChatReportsResponse]
//	@Router			/api/chats/_reports [get]
func (c *ChatReportController) List(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	userAuth := ctxuserauth.Get(ctx.UserContext())
	res, err := c.Usecase.List(ctx.UserContext(), dto.ListChatReportsRequest{AdminID: userAuth.ID, Resolved: ctx.QueryBool("resolved"), BeforeID: int64(ctx.QueryInt("before_id", 0)), Limit: ctx.QueryInt("limit", 0)})
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*ChatReportController).List")
	}

	return response.Data(ctx, http.StatusOK, res)
}

// Get godoc
//
//	@Summary		Get a chat report
//	@Description	Get a report with the last 50 messages before it. Admins only.
//	@Tags			chat
//	@Security		SimpleApiKeyAuth
//	@Param			id	path		int	true	"Report ID"
//	@Success		200	{object}	response.WebResponse[dto.ChatReportDetailResponse]
//	@Router			/api/chats/_reports/{id} [get]
func (c *ChatReportController) Get(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	userAuth := ctxuserauth.Get(ctx.UserContext())
	id, err := parseChatID(ctx, "id", "http.(*ChatReportController).Get")
	if err != nil {
		return err
	}
	res, err := c.Usecase.Get(ctx.UserContext(), dto.ChatReportRequest{AdminID: userAuth.ID, ID: id})
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*ChatReportController).Get")
	}

	return response.Data(ctx, http.StatusOK, res)
}

// GetPhoto godoc
//
//	@Summary		Get a photo of a chat report
//	@Description	Get a photo of the messages that belong to the report. Admins only.
//	@Tags			chat
//	@Security		SimpleApiKeyAuth
//	@Param			id		path	int	true	"Report ID"
//	@Param			chatId	path	int	true	"Message ID"
//	@Success		200		{file}	file
//	@Router			/api/chats/_reports/{id}/photos/{chatId} [get]
func (c *ChatReportController) GetPhoto(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	userAuth := ctxuserauth.Get(ctx.UserContext())
	id, err := parseChatID(ctx, "id", "http.(*ChatReportController).GetPhoto")
	if err != nil {
		return err
	}
	chatID, err := parseChatID(ctx, "chatId", "http.(*ChatReportController).GetPhoto")
	if err != nil {
		return err
	}
	res, err := c.Usecase.GetPhoto(ctx.UserContext(), dto.GetChatReportPhotoRequest{AdminID: userAuth.ID, ID: id, ChatID: chatID})
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*ChatReportController).GetPhoto")
	}

	return sendPhoto(ctx, res)
}

// Resolve godoc
//
//	@Summary		Resolve a chat report
//	@Description	Close a report. Admins only.
//	@Tags			chat
//	@Security		SimpleApiKeyAuth
//	@Param			id	path		int	true	"Report ID"
//	@Success		200	{object}	response.WebResponse[bool]
//	@Router			/api/chats/_reports/{id}/resolve [put]
func (c *ChatReportController) Resolve(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	userAuth := ctxuserauth.Get(ctx.UserContext())
	id, err := parseChatID(ctx, "id", "http.(*ChatReportController).Resolve")
	if err != nil {
		return err
	}
	err = c.Usecase.Resolve(ctx.UserContext(), dto.ChatReportRequest{AdminID: userAuth.ID, ID: id})
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*ChatReportController).Resolve")
	}

	return response.Data(ctx, http.StatusOK, true)
}
