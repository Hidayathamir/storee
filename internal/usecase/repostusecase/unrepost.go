package repostusecase

import (
	"context"
	"net/http"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/pkg/ctx/ctxuserauth"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/validatorkit"
)

func (u *RepostUsecaseImpl) Unrepost(ctx context.Context, req dto.UnrepostImageRequest) error {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return errkit.AddFuncName(err, "repostusecase.(*RepostUsecaseImpl).Unrepost")
	}

	userAuth := ctxuserauth.Get(ctx)

	_, err = u.RepostRepository.DeleteByUserIDAndImageID(ctx, u.DB, userAuth.ID, req.ImageID)
	if err != nil {
		return errkit.AddFuncName(err, "repostusecase.(*RepostUsecaseImpl).Unrepost")
	}

	return nil
}
