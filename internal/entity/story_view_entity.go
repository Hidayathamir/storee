package entity

import (
	"time"

	"github.com/Hidayathamir/storee/pkg/constant/table"
)

// StoryView is one viewer having seen one story. The (story_id,
// viewer_user_id) pair is unique, so a repeat view is a no-op.
type StoryView struct {
	ID           int64     `gorm:"column:id;primaryKey"`
	StoryID      int64     `gorm:"column:story_id"`
	ViewerUserID int64     `gorm:"column:viewer_user_id"`
	CreatedAt    time.Time `gorm:"column:created_at;autoCreateTime"`
}

func (s *StoryView) TableName() string {
	return table.StoryView
}

type StoryViewList []StoryView

// StoryViewer is a view joined with the viewer's public profile. It spells the
// profile fields out instead of embedding User: embedding would make gorm
// apply User's soft-delete scope against story_views, which has no deleted_at.
type StoryViewer struct {
	UserID    int64  `gorm:"column:user_id"`
	Username  string `gorm:"column:username"`
	Name      string `gorm:"column:name"`
	AvatarURL string `gorm:"column:avatar_url"`
	// StoryViewID is the view row's own id, used as the cursor tie-breaker so
	// paging orders by when the story was seen, not by the viewer's id.
	StoryViewID int64     `gorm:"column:story_view_id"`
	SeenAt      time.Time `gorm:"column:seen_at"`
}

type StoryViewerList []StoryViewer
