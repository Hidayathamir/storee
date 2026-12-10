package converter

import (
	"context"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/ctx/ctxuserauth"
)

func DtoSaveImageRequestToEntitySavedPost(ctx context.Context, req dto.SaveImageRequest, savedPost *entity.SavedPost) {
	userAuth := ctxuserauth.Get(ctx)
	savedPost.UserID = userAuth.ID
	savedPost.ImageID = req.ImageID
}

func EntitySavedImageListToDtoImageResponseList(savedImageList entity.SavedImageList, res *dto.ImageResponseList) {
	for _, savedImage := range savedImageList {
		r := dto.ImageResponse{}
		EntityImageToDtoImageResponse(savedImage.Image, &r)
		*res = append(*res, r)
	}
}
