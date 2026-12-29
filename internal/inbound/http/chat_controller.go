package http

import (
	"net/http"
	"strconv"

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

type ChatController struct {
	Cfg     *config.Config
	Usecase chatusecase.ChatUsecase
}

func NewChatController(cfg *config.Config, usecase chatusecase.ChatUsecase) *ChatController {
	return &ChatController{
		Cfg:     cfg,
		Usecase: usecase,
	}
}

func parseChatPeerID(ctx *fiber.Ctx, caller string) (int64, error) {
	id, err := strconv.ParseInt(ctx.Params("userId"), 10, 64)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return 0, errkit.AddFuncName(err, caller)
	}
	return id, nil
}

// Send godoc
//
//	@Summary		Send a chat message
//	@Description	Write to a shop, to a customer of your shop, or to a user who wrote to you. The same client_message_id stores the message only once.
//	@Tags			chat
//	@Security		SimpleApiKeyAuth
//	@Param			request	body		dto.SendChatRequest	true	"Send Chat Request"
//	@Success		200		{object}	response.WebResponse[dto.ChatResponse]
//	@Router			/api/chats [post]
func (c *ChatController) Send(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	userAuth := ctxuserauth.Get(ctx.UserContext())

	req := dto.SendChatRequest{}
	if err := ctx.BodyParser(&req); err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*ChatController).Send")
	}
	req.UserID = userAuth.ID

	res, err := c.Usecase.Send(ctx.UserContext(), req)
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*ChatController).Send")
	}

	return response.Data(ctx, http.StatusOK, res)
}

// ListConversations godoc
//
//	@Summary		List conversations
//	@Description	List the last message with every chat partner, newest first
//	@Tags			chat
//	@Security		SimpleApiKeyAuth
//	@Param			before_id	query		int	false	"Id of the last message of the previous page"
//	@Param			limit		query		int	false	"Limit"
//	@Success		200			{object}	response.WebResponse[dto.ListConversationsResponse]
//	@Router			/api/chats [get]
func (c *ChatController) ListConversations(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	userAuth := ctxuserauth.Get(ctx.UserContext())

	req := dto.ListConversationsRequest{UserID: userAuth.ID, BeforeID: int64(ctx.QueryInt("before_id", 0)), Limit: ctx.QueryInt("limit", 0)}
	res, err := c.Usecase.ListConversations(ctx.UserContext(), req)
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*ChatController).ListConversations")
	}

	return response.Data(ctx, http.StatusOK, res)
}

// UnreadCount godoc
//
//	@Summary		Get unread chat count
//	@Description	Report how many messages to the current user are unread
//	@Tags			chat
//	@Security		SimpleApiKeyAuth
//	@Success		200	{object}	response.WebResponse[dto.UnreadCountResponse]
//	@Router			/api/chats/unread-count [get]
func (c *ChatController) UnreadCount(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	userAuth := ctxuserauth.Get(ctx.UserContext())

	res, err := c.Usecase.UnreadCount(ctx.UserContext(), dto.GetUnreadCountRequest{UserID: userAuth.ID})
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*ChatController).UnreadCount")
	}

	return response.Data(ctx, http.StatusOK, res)
}

// GetThread godoc
//
//	@Summary		Get a conversation
//	@Description	List the messages with one user, newest first
//	@Tags			chat
//	@Security		SimpleApiKeyAuth
//	@Param			userId		path		int	true	"User ID of the chat partner"
//	@Param			before_id	query		int	false	"Id of the oldest message of the previous page"
//	@Param			limit		query		int	false	"Limit"
//	@Success		200			{object}	response.WebResponse[dto.ThreadResponse]
//	@Router			/api/chats/{userId} [get]
func (c *ChatController) GetThread(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	userAuth := ctxuserauth.Get(ctx.UserContext())

	peerID, err := parseChatPeerID(ctx, "http.(*ChatController).GetThread")
	if err != nil {
		return err
	}
	req := dto.GetThreadRequest{UserID: userAuth.ID, PeerID: peerID, BeforeID: int64(ctx.QueryInt("before_id", 0)), Limit: ctx.QueryInt("limit", 0)}
	res, err := c.Usecase.GetThread(ctx.UserContext(), req)
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*ChatController).GetThread")
	}

	return response.Data(ctx, http.StatusOK, res)
}

// MarkRead godoc
//
//	@Summary		Mark a conversation read
//	@Description	Mark the messages of one user as read, up to the last message that the current user saw
//	@Tags			chat
//	@Security		SimpleApiKeyAuth
//	@Param			userId	path		int						true	"User ID of the chat partner"
//	@Param			request	body		dto.MarkChatReadRequest	true	"Mark Chat Read Request"
//	@Success		200		{object}	response.WebResponse[bool]
//	@Router			/api/chats/{userId}/read [put]
func (c *ChatController) MarkRead(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	userAuth := ctxuserauth.Get(ctx.UserContext())

	peerID, err := parseChatPeerID(ctx, "http.(*ChatController).MarkRead")
	if err != nil {
		return err
	}
	req := dto.MarkChatReadRequest{}
	if err := ctx.BodyParser(&req); err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*ChatController).MarkRead")
	}
	req.UserID, req.PeerID = userAuth.ID, peerID

	err = c.Usecase.MarkRead(ctx.UserContext(), req)
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*ChatController).MarkRead")
	}

	return response.Data(ctx, http.StatusOK, true)
}
