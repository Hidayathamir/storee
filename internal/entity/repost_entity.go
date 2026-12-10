package entity

import (
	"time"

	"github.com/Hidayathamir/storee/pkg/constant/table"
)

type Repost struct {
	ID        int64     `gorm:"column:id;primaryKey"`
	UserID    int64     `gorm:"column:user_id"`
	ImageID   int64     `gorm:"column:image_id"`
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime"`
}

func (r *Repost) TableName() string {
	return table.Repost
}

type RepostList []Repost

// ImageActivity is an image surfaced in a grid by either its own publish time
// or by a repost. ActivityID is the image id for an own post and the repost id
// for a repost, so one keyset cursor can page either source; the merged lists
// negate it for reposts to keep the ordering total.
type ImageActivity struct {
	Image
	RepostID          int64      `gorm:"column:repost_id"`
	RepostedByUserID  int64      `gorm:"column:reposted_by_user_id"`
	RepostedAt        *time.Time `gorm:"column:reposted_at"`
	ActivityCreatedAt time.Time  `gorm:"column:activity_created_at"`
	ActivityID        int64      `gorm:"column:activity_id"`
}

type ImageActivityList []ImageActivity
