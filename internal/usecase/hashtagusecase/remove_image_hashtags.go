package hashtagusecase

import (
	"context"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"gorm.io/gorm"
)

// RemoveImageHashtags drops an image's links; the shared hashtag rows stay so
// other posts and the tag page keep working.
func (u *HashtagUsecaseImpl) RemoveImageHashtags(ctx context.Context, db *gorm.DB, req dto.RemoveImageHashtagsRequest) error {
	err := u.HashtagRepository.DeleteImageHashtagsByImageID(ctx, db, req.ImageID)
	if err != nil {
		return errkit.AddFuncName(err, "hashtagusecase.(*HashtagUsecaseImpl).RemoveImageHashtags")
	}
	return nil
}
