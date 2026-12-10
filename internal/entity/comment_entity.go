package entity

import (
	"time"

	"github.com/Hidayathamir/storee/pkg/constant/table"
	"gorm.io/gorm"
)

type Comment struct {
	ID              int64          `gorm:"column:id;primaryKey"`
	UserID          int64          `gorm:"column:user_id"`
	ImageID         int64          `gorm:"column:image_id"`
	ParentCommentID *int64         `gorm:"column:parent_comment_id"`
	Comment         string         `gorm:"column:comment"`
	CreatedAt       time.Time      `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt       time.Time      `gorm:"column:updated_at;autoUpdateTime"`
	DeletedAt       gorm.DeletedAt `gorm:"column:deleted_at"`
}

func (c *Comment) TableName() string {
	return table.Comment
}

type CommentList []Comment
