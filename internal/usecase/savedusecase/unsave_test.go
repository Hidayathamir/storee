package savedusecase_test

import (
	"context"
	"testing"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/mock"
	"github.com/Hidayathamir/storee/internal/usecase/savedusecase"
	"github.com/Hidayathamir/storee/pkg/ctx/ctxuserauth"
	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestSavedUsecaseImpl_Unsave_Success(t *testing.T) {
	SavedRepository := &mock.SavedRepositoryMock{}

	u := &savedusecase.SavedUsecaseImpl{
		SavedRepository: SavedRepository,
	}

	var gotUserID, gotImageID int64
	SavedRepository.DeleteByUserIDAndImageIDFunc = func(ctx context.Context, db *gorm.DB, userID int64, imageID int64) (int64, error) {
		gotUserID, gotImageID = userID, imageID
		return 1, nil
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7})

	err := u.Unsave(ctx, dto.UnsaveImageRequest{ImageID: 100})

	require.Nil(t, err)
	assert.Equal(t, int64(7), gotUserID)
	assert.Equal(t, int64(100), gotImageID)
}

func TestSavedUsecaseImpl_Unsave_Success_NotSaved(t *testing.T) {
	SavedRepository := &mock.SavedRepositoryMock{}

	u := &savedusecase.SavedUsecaseImpl{
		SavedRepository: SavedRepository,
	}

	SavedRepository.DeleteByUserIDAndImageIDFunc = func(ctx context.Context, db *gorm.DB, userID int64, imageID int64) (int64, error) {
		return 0, nil
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7})

	err := u.Unsave(ctx, dto.UnsaveImageRequest{ImageID: 100})

	require.Nil(t, err)
}

func TestSavedUsecaseImpl_Unsave_Fail_ValidateStruct(t *testing.T) {
	u := &savedusecase.SavedUsecaseImpl{}

	err := u.Unsave(context.Background(), dto.UnsaveImageRequest{})

	require.NotNil(t, err)
	var verrs validator.ValidationErrors
	require.ErrorAs(t, err, &verrs)
}

func TestSavedUsecaseImpl_Unsave_Fail_Delete(t *testing.T) {
	SavedRepository := &mock.SavedRepositoryMock{}

	u := &savedusecase.SavedUsecaseImpl{
		SavedRepository: SavedRepository,
	}

	SavedRepository.DeleteByUserIDAndImageIDFunc = func(ctx context.Context, db *gorm.DB, userID int64, imageID int64) (int64, error) {
		return 0, assert.AnError
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7})

	err := u.Unsave(ctx, dto.UnsaveImageRequest{ImageID: 100})

	require.ErrorIs(t, err, assert.AnError)
}
