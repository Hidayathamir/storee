package http

import (
	"net/http"
	"strconv"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/inbound/http/response"
	"github.com/Hidayathamir/storee/internal/usecase/notificationusecase"
	"github.com/Hidayathamir/storee/pkg/ctx/ctxuserauth"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/telemetry"
	"github.com/gofiber/fiber/v2"
)

type NotificationController struct {
	Cfg     *config.Config
	Usecase notificationusecase.NotificationUsecase
}

func NewNotificationController(cfg *config.Config, usecase notificationusecase.NotificationUsecase) *NotificationController {
	return &NotificationController{
		Cfg:     cfg,
		Usecase: usecase,
	}
}

func parseNotificationID(ctx *fiber.Ctx, caller string) (int64, error) {
	id, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return 0, errkit.AddFuncName(err, caller)
	}
	return id, nil
}

// List godoc
//
//	@Summary		List notifications
//	@Description	List the current user notifications, newest first, cursor paginated
//	@Tags			notification
//	@Security		SimpleApiKeyAuth
//	@Param			cursor	query		string	false	"Cursor"
//	@Param			limit	query		int		false	"Limit"
//	@Success		200		{object}	response.WebResponse[dto.ListNotificationsResponse]
//	@Router			/api/notifications [get]
func (c *NotificationController) List(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	userAuth := ctxuserauth.Get(ctx.UserContext())

	req := dto.ListNotificationsRequest{UserID: userAuth.ID, Cursor: ctx.Query("cursor"), Limit: ctx.QueryInt("limit", 0)}

	res, err := c.Usecase.List(ctx.UserContext(), req)
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*NotificationController).List")
	}

	return response.Data(ctx, http.StatusOK, res)
}

// UnreadCount godoc
//
//	@Summary		Get unread notification count
//	@Description	Report how many notifications of the current user are unread
//	@Tags			notification
//	@Security		SimpleApiKeyAuth
//	@Success		200	{object}	response.WebResponse[dto.UnreadCountResponse]
//	@Router			/api/notifications/unread-count [get]
func (c *NotificationController) UnreadCount(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	userAuth := ctxuserauth.Get(ctx.UserContext())

	res, err := c.Usecase.UnreadCount(ctx.UserContext(), dto.GetUnreadCountRequest{UserID: userAuth.ID})
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*NotificationController).UnreadCount")
	}

	return response.Data(ctx, http.StatusOK, res)
}

// MarkRead godoc
//
//	@Summary		Mark notification read
//	@Description	Mark one notification of the current user as read; repeating the mark is a no-op
//	@Tags			notification
//	@Security		SimpleApiKeyAuth
//	@Param			id	path		int	true	"Notification ID"
//	@Success		200	{object}	response.WebResponse[dto.NotificationResponse]
//	@Router			/api/notifications/{id}/read [put]
func (c *NotificationController) MarkRead(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	userAuth := ctxuserauth.Get(ctx.UserContext())

	id, err := parseNotificationID(ctx, "http.(*NotificationController).MarkRead")
	if err != nil {
		return err
	}

	res, err := c.Usecase.MarkRead(ctx.UserContext(), dto.MarkNotificationReadRequest{ID: id, UserID: userAuth.ID})
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*NotificationController).MarkRead")
	}

	return response.Data(ctx, http.StatusOK, res)
}

// MarkAllRead godoc
//
//	@Summary		Mark all notifications read
//	@Description	Mark every notification of the current user as read
//	@Tags			notification
//	@Security		SimpleApiKeyAuth
//	@Success		200	{object}	response.WebResponse[string]
//	@Router			/api/notifications/read-all [put]
func (c *NotificationController) MarkAllRead(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	userAuth := ctxuserauth.Get(ctx.UserContext())

	if err := c.Usecase.MarkAllRead(ctx.UserContext(), dto.MarkAllNotificationsReadRequest{UserID: userAuth.ID}); err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*NotificationController).MarkAllRead")
	}

	return response.Data(ctx, http.StatusOK, "ok")
}
