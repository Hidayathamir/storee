package entity

import (
	"time"

	"github.com/Hidayathamir/storee/pkg/constant/table"
)

// Hashtag is a normalized, globally shared tag: #Go and #go are the same row.
// A hashtag outlives the images that referenced it, so deleting every post that
// used one leaves an empty tag rather than dropping the row.
type Hashtag struct {
	ID        int64     `gorm:"column:id;primaryKey"`
	Name      string    `gorm:"column:name"`
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime"`
}

func (h *Hashtag) TableName() string {
	return table.Hashtag
}

type HashtagList []Hashtag

// ImageHashtag links an image to a hashtag parsed from its caption.
type ImageHashtag struct {
	ID        int64     `gorm:"column:id;primaryKey"`
	ImageID   int64     `gorm:"column:image_id"`
	HashtagID int64     `gorm:"column:hashtag_id"`
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime"`
}

func (i *ImageHashtag) TableName() string {
	return table.ImageHashtag
}

type ImageHashtagList []ImageHashtag
