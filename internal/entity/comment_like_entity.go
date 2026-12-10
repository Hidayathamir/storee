package entity

import (
	"time"

	"github.com/Hidayathamir/storee/pkg/constant/table"
)

type CommentLike struct {
	ID        int64     `gorm:"column:id;primaryKey"`
	UserID    int64     `gorm:"column:user_id"`
	CommentID int64     `gorm:"column:comment_id"`
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime"`
}

func (c *CommentLike) TableName() string {
	return table.CommentLike
}

type CommentLikeList []CommentLike
