package http

import (
	"io"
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

func parseChatID(ctx *fiber.Ctx, param string, caller string) (int64, error) {
	id, err := strconv.ParseInt(ctx.Params(param), 10, 64)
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

	peerID, err := parseChatID(ctx, "userId", "http.(*ChatController).GetThread")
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

	peerID, err := parseChatID(ctx, "userId", "http.(*ChatController).MarkRead")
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

// SendPhoto godoc
//
//	@Summary		Send a chat photo
//	@Description	Send one JPEG, PNG, WebP or GIF photo of up to 10 MB as its own message. The rules are the same as for a text message.
//	@Tags			chat
//	@Security		SimpleApiKeyAuth
//	@Accept			multipart/form-data
//	@Param			userId				path		int		true	"User ID of the chat partner"
//	@Param			client_message_id	formData	string	true	"Id from the client; the same id stores the photo only once"
//	@Param			file				formData	file	true	"Photo"
//	@Success		200					{object}	response.WebResponse[dto.ChatResponse]
//	@Router			/api/chats/{userId}/photos [post]
func (c *ChatController) SendPhoto(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	userAuth := ctxuserauth.Get(ctx.UserContext())
	peerID, err := parseChatID(ctx, "userId", "http.(*ChatController).SendPhoto")
	if err != nil {
		return err
	}
	data, err := readFormFile(ctx)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*ChatController).SendPhoto")
	}

	req := dto.SendChatPhotoRequest{UserID: userAuth.ID, RecipientID: peerID, ClientMessageID: ctx.FormValue("client_message_id"), Data: data}
	res, err := c.Usecase.SendPhoto(ctx.UserContext(), req)
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*ChatController).SendPhoto")
	}

	return response.Data(ctx, http.StatusOK, res)
}

func readFormFile(ctx *fiber.Ctx) ([]byte, error) {
	header, err := ctx.FormFile("file")
	if err != nil {
		return nil, errkit.AddFuncName(err, "http.readFormFile")
	}
	file, err := header.Open()
	if err != nil {
		return nil, errkit.AddFuncName(err, "http.readFormFile")
	}
	defer func() { _ = file.Close() }()
	data, err := io.ReadAll(file)
	if err != nil {
		return nil, errkit.AddFuncName(err, "http.readFormFile")
	}
	return data, nil
}

// GetPhoto godoc
//
//	@Summary		Get a chat photo
//	@Description	Get the photo of a message. Only the sender and the recipient can see it.
//	@Tags			chat
//	@Security		SimpleApiKeyAuth
//	@Produce		image/jpeg
//	@Param			id	path	int	true	"Message ID"
//	@Success		200	{file}	file
//	@Router			/api/chats/photos/{id} [get]
func (c *ChatController) GetPhoto(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	userAuth := ctxuserauth.Get(ctx.UserContext())
	id, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*ChatController).GetPhoto")
	}
	res, err := c.Usecase.GetPhoto(ctx.UserContext(), dto.GetChatPhotoRequest{UserID: userAuth.ID, ID: id})
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*ChatController).GetPhoto")
	}

	return sendPhoto(ctx, res)
}

func sendPhoto(ctx *fiber.Ctx, photo dto.ChatPhotoResponse) error {
	// The reason nothing keeps a copy is because the next user of the same browser must not open the photo.
	ctx.Set(fiber.HeaderCacheControl, "private, no-store")
	ctx.Set(fiber.HeaderXContentTypeOptions, "nosniff")
	ctx.Set(fiber.HeaderContentType, photo.ContentType)
	return ctx.Send(photo.Data)
}

// Block godoc
//
//	@Summary		Block a chat partner
//	@Description	Stop the messages between the current user and the chat partner, in both directions. Orders still work.
//	@Tags			chat
//	@Security		SimpleApiKeyAuth
//	@Param			userId	path		int	true	"User ID of the chat partner"
//	@Success		200		{object}	response.WebResponse[bool]
//	@Router			/api/chats/{userId}/block [put]
func (c *ChatController) Block(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	userAuth := ctxuserauth.Get(ctx.UserContext())
	peerID, err := parseChatID(ctx, "userId", "http.(*ChatController).Block")
	if err != nil {
		return err
	}
	err = c.Usecase.Block(ctx.UserContext(), dto.BlockChatRequest{UserID: userAuth.ID, PeerID: peerID})
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*ChatController).Block")
	}

	return response.Data(ctx, http.StatusOK, true)
}

// Unblock godoc
//
//	@Summary		Unblock a chat partner
//	@Description	Remove the block of the current user
//	@Tags			chat
//	@Security		SimpleApiKeyAuth
//	@Param			userId	path		int	true	"User ID of the chat partner"
//	@Success		200		{object}	response.WebResponse[bool]
//	@Router			/api/chats/{userId}/block [delete]
func (c *ChatController) Unblock(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	userAuth := ctxuserauth.Get(ctx.UserContext())
	peerID, err := parseChatID(ctx, "userId", "http.(*ChatController).Unblock")
	if err != nil {
		return err
	}
	err = c.Usecase.Unblock(ctx.UserContext(), dto.BlockChatRequest{UserID: userAuth.ID, PeerID: peerID})
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*ChatController).Unblock")
	}

	return response.Data(ctx, http.StatusOK, true)
}
