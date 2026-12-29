package entity

import (
	"time"

	"github.com/Hidayathamir/storee/pkg/constant/table"
)

// ProductReport tells the admins about a product that breaks the rules.
type ProductReport struct {
	ID         int64      `gorm:"column:id;primaryKey"`
	ProductID  int64      `gorm:"column:product_id"`
	ReporterID int64      `gorm:"column:reporter_id"`
	Reason     string     `gorm:"column:reason"`
	Note       string     `gorm:"column:note"`
	ResolvedAt *time.Time `gorm:"column:resolved_at"`
	ResolvedBy *int64     `gorm:"column:resolved_by"`
	CreatedAt  time.Time  `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt  time.Time  `gorm:"column:updated_at;autoUpdateTime"`
	Product    *Product   `gorm:"foreignKey:ProductID;references:ID"`
	Reporter   *User      `gorm:"foreignKey:ReporterID;references:ID"`
}

func (r *ProductReport) TableName() string {
	return table.ProductReport
}

type ProductReportList []ProductReport
