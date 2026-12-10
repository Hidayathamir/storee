package entity

import (
	"time"

	"github.com/Hidayathamir/storee/pkg/constant/table"
	"gorm.io/gorm"
)

const (
	NotificationTypeFollow  = "follow"
	NotificationTypeLike    = "like"
	NotificationTypeComment = "comment"
	NotificationTypeNewPost = "new_post"
	NotificationTypeMention = "mention"
	NotificationTypeTag     = "tag"
)

// Notification source types identify what a mention refers to. They are stored
// together with the source id so the mention set can be rebuilt when the text
// changes and removed when the source is deleted.
const (
	NotificationSourceImage   = "image"
	NotificationSourceComment = "comment"
)

type Notification struct {
	ID         int64          `gorm:"column:id;primaryKey"`
	UserID     int64          `gorm:"column:user_id"`
	ActorID    int64          `gorm:"column:actor_id"`
	Type       string         `gorm:"column:type"`
	ImageID    int64          `gorm:"column:image_id"`
	SourceType string         `gorm:"column:source_type"`
	SourceID   int64          `gorm:"column:source_id"`
	IsRead     bool           `gorm:"column:is_read"`
	CreatedAt  time.Time      `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt  time.Time      `gorm:"column:updated_at;autoUpdateTime"`
	DeletedAt  gorm.DeletedAt `gorm:"column:deleted_at"`
}

type NotificationList []Notification

func (n *Notification) IsValid() bool {
	switch n.Type {
	case NotificationTypeFollow, NotificationTypeLike, NotificationTypeComment, NotificationTypeNewPost, NotificationTypeMention, NotificationTypeTag:
		return true
	default:
		return false
	}
}

func (n *Notification) TableName() string {
	return table.Notification
}
