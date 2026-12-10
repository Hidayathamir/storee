package entity

import (
	"time"

	"github.com/Hidayathamir/storee/pkg/constant/table"
	"gorm.io/gorm"
)

type Story struct {
	ID        int64          `gorm:"column:id;primaryKey"`
	UserID    int64          `gorm:"column:user_id"`
	ImageURL  string         `gorm:"column:image_url"`
	CreatedAt time.Time      `gorm:"column:created_at;autoCreateTime"`
	ExpiresAt time.Time      `gorm:"column:expires_at"`
	DeletedAt gorm.DeletedAt `gorm:"column:deleted_at"`
}

func (s *Story) TableName() string {
	return table.Story
}

type StoryList []Story
