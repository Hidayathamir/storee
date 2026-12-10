package converter

import (
	"time"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
)

// DtoHashtagNamesToEntityHashtagList turns parsed tag names into the rows to
// upsert. Names are already normalized by pkg/hashtag.
func DtoHashtagNamesToEntityHashtagList(names []string, hashtagList *entity.HashtagList) {
	for _, name := range names {
		*hashtagList = append(*hashtagList, entity.Hashtag{Name: name})
	}
}

// EntityImageListToDtoHashtagImagesResponse builds the tag page envelope. The
// cursor is taken from the last image, so pages stay ordered by post time.
func EntityImageListToDtoHashtagImagesResponse(imageList entity.ImageList, tag string, hasMore bool, lastCreatedAt time.Time, lastID int64, res *dto.HashtagImagesResponse) {
	imageResponseList := dto.ImageResponseList{}
	EntityImageListToDtoImageResponseList(imageList, &imageResponseList)

	res.Tag = tag
	res.CursorPage = dto.PageFrom(imageResponseList, hasMore, lastCreatedAt, lastID)
}
