package hashtagusecase

import (
	"context"

	"github.com/Hidayathamir/storee/internal/converter"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/hashtag"
	"gorm.io/gorm"
)

// SyncImageHashtags makes the image's hashtag links match its caption: tags are
// re-parsed, unknown tags are created, and links the caption no longer mentions
// are dropped. It is idempotent, so a repeat confirm or a caption edit that
// keeps the same tags rewrites the same rows.
func (u *HashtagUsecaseImpl) SyncImageHashtags(ctx context.Context, db *gorm.DB, req dto.SyncImageHashtagsRequest) error {
	hashtagList := entity.HashtagList{}
	converter.DtoHashtagNamesToEntityHashtagList(hashtag.Extract(req.Caption), &hashtagList)

	err := u.HashtagRepository.UpsertByNames(ctx, db, &hashtagList)
	if err != nil {
		return errkit.AddFuncName(err, "hashtagusecase.(*HashtagUsecaseImpl).SyncImageHashtags")
	}

	hashtagIDs := make([]int64, 0, len(hashtagList))
	for _, hashtagRow := range hashtagList {
		hashtagIDs = append(hashtagIDs, hashtagRow.ID)
	}

	err = u.HashtagRepository.ReplaceImageHashtags(ctx, db, req.ImageID, hashtagIDs)
	if err != nil {
		return errkit.AddFuncName(err, "hashtagusecase.(*HashtagUsecaseImpl).SyncImageHashtags")
	}

	return nil
}
