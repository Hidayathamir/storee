package entity

import (
	"time"

	"github.com/Hidayathamir/storee/pkg/constant/table"
)

// Chat is one message from one user to another. ClientMessageID comes from the
// client, so a repeated request does not store the message again. ProductID is the
// product that the message is about. A message has a Content or a PhotoKey.
type Chat struct {
	ID              int64      `gorm:"column:id;primaryKey"`
	SenderID        int64      `gorm:"column:sender_id"`
	RecipientID     int64      `gorm:"column:recipient_id"`
	Content         string     `gorm:"column:content"`
	ClientMessageID string     `gorm:"column:client_message_id"`
	ProductID       *int64     `gorm:"column:product_id"`
	PhotoKey        *string    `gorm:"column:photo_key"`
	ReadAt          *time.Time `gorm:"column:read_at"`
	CreatedAt       time.Time  `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt       time.Time  `gorm:"column:updated_at;autoUpdateTime"`
}

func (c *Chat) TableName() string {
	return table.Chat
}

type ChatList []Chat

// Conversation is the last message with one peer and the number of messages from
// that peer that the user did not read.
type Conversation struct {
	Chat
	UnreadCount int64 `gorm:"column:unread_count"`
}

// PeerID returns the other user of the conversation.
func (c *Conversation) PeerID(userID int64) int64 {
	if c.SenderID == userID {
		return c.RecipientID
	}
	return c.SenderID
}

type ConversationList []Conversation
