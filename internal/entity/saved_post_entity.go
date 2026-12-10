package entity

import (
	"time"

	"github.com/Hidayathamir/storee/pkg/constant/table"
)

type SavedPost struct {
	ID        int64     `gorm:"column:id;primaryKey"`
	UserID    int64     `gorm:"column:user_id"`
	ImageID   int64     `gorm:"column:image_id"`
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime"`
}

func (s *SavedPost) TableName() string {
	return table.SavedPost
}

type SavedPostList []SavedPost

// SavedImage is a saved post joined with its image. The save cursor (saved_at,
// saved_post_id) is kept separate from the image's own timestamps so the list
// can page by when the user saved, not when the image was posted.
type SavedImage struct {
	Image
	SavedPostID int64     `gorm:"column:saved_post_id"`
	SavedAt     time.Time `gorm:"column:saved_at"`
}

type SavedImageList []SavedImage
