package entity

import (
	"time"

	"github.com/Hidayathamir/storee/pkg/constant/table"
)

// ChatBlock stops the messages between two users, in both directions.
type ChatBlock struct {
	BlockerID int64     `gorm:"column:blocker_id;primaryKey;autoIncrement:false"`
	BlockedID int64     `gorm:"column:blocked_id;primaryKey;autoIncrement:false"`
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime"`
}

func (c *ChatBlock) TableName() string {
	return table.ChatBlock
}

type ChatBlockList []ChatBlock
