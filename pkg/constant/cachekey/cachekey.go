package cachekey

import "fmt"

func UserID(id int64) string {
	return fmt.Sprintf("user:%d", id)
}

// ChatChanged is the channel that carries the ID of a user whose chats changed.
const ChatChanged = "chat:changed"

// NotificationCreated is the channel that carries the ID of a user with a new notification.
const NotificationCreated = "notification:created"
