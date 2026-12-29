package entity

import (
	"time"

	"github.com/Hidayathamir/storee/pkg/constant/table"
)

// ChatReport tells the admins about the messages of a user. LastChatID is the newest
// message at that time: an admin sees nothing that the two users write later.
type ChatReport struct {
	ID         int64      `gorm:"column:id;primaryKey"`
	ReporterID int64      `gorm:"column:reporter_id"`
	ReportedID int64      `gorm:"column:reported_id"`
	LastChatID int64      `gorm:"column:last_chat_id"`
	Reason     string     `gorm:"column:reason"`
	Note       string     `gorm:"column:note"`
	ResolvedAt *time.Time `gorm:"column:resolved_at"`
	ResolvedBy *int64     `gorm:"column:resolved_by"`
	CreatedAt  time.Time  `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt  time.Time  `gorm:"column:updated_at;autoUpdateTime"`
}

func (c *ChatReport) TableName() string {
	return table.ChatReport
}

type ChatReportList []ChatReport
