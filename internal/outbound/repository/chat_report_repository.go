package repository

import (
	"context"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/entity"
	"gorm.io/gorm"
)

//go:generate moq -out=../../mock/MockRepositoryChatReport.go -pkg=mock . ChatReportRepository

type ChatReportRepository interface {
	Create(ctx context.Context, db *gorm.DB, report *entity.ChatReport) error
	FindByID(ctx context.Context, db *gorm.DB, report *entity.ChatReport, id int64, adminID int64) error
	FindPage(ctx context.Context, db *gorm.DB, reportList *entity.ChatReportList, adminID int64, resolved bool, beforeID int64, limit int) error
	Resolve(ctx context.Context, db *gorm.DB, id int64, adminID int64) error
}

var _ ChatReportRepository = &ChatReportRepositoryImpl{}

type ChatReportRepositoryImpl struct {
	Cfg *config.Config
}

func NewChatReportRepository(cfg *config.Config) *ChatReportRepositoryImpl {
	return &ChatReportRepositoryImpl{
		Cfg: cfg,
	}
}
