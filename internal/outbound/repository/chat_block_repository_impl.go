package repository

import (
	"context"

	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/constant/column"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// Create stores the block. A second block of the same user changes nothing.
func (r *ChatBlockRepositoryImpl) Create(ctx context.Context, db *gorm.DB, block *entity.ChatBlock) error {
	err := db.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(block).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*ChatBlockRepositoryImpl).Create")
	}
	return nil
}

func (r *ChatBlockRepositoryImpl) Delete(ctx context.Context, db *gorm.DB, blockerID int64, blockedID int64) error {
	err := db.WithContext(ctx).
		Where(column.BlockerID.Eq(blockerID)).
		Where(column.BlockedID.Eq(blockedID)).
		Delete(&entity.ChatBlock{}).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*ChatBlockRepositoryImpl).Delete")
	}
	return nil
}

// FindBetween finds the blocks between two users, in both directions.
func (r *ChatBlockRepositoryImpl) FindBetween(ctx context.Context, db *gorm.DB, blockList *entity.ChatBlockList, userID int64, peerID int64) error {
	err := db.WithContext(ctx).
		Where(db.Where(column.BlockerID.Eq(userID)).Where(column.BlockedID.Eq(peerID))).
		Or(db.Where(column.BlockerID.Eq(peerID)).Where(column.BlockedID.Eq(userID))).
		Find(blockList).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*ChatBlockRepositoryImpl).FindBetween")
	}
	return nil
}
