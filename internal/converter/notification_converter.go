package converter

import (
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
)

func EntityNotificationToDtoNotificationResponse(notification entity.Notification, res *dto.NotificationResponse) {
	res.ID = notification.ID
	res.UserID = notification.UserID
	res.OrderID = notification.OrderID
	res.ProductID = notification.ProductID
	res.Type = notification.Type
	res.Title = notification.Title
	res.Message = notification.Message
	res.ReadAt = notification.ReadAt
	res.CreatedAt = notification.CreatedAt
	res.UpdatedAt = notification.UpdatedAt
}
