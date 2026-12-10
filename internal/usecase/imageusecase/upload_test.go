package imageusecase_test

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/internal/mock"
	"github.com/Hidayathamir/storee/internal/usecase/imageusecase"
	"github.com/Hidayathamir/storee/pkg/ctx/ctxuserauth"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestImageUsecaseImpl_PresignUpload_Success(t *testing.T) {
	cfg := config.NewConfig()
	s3Client := &mock.S3ClientMock{}

	u := &imageusecase.ImageUsecaseImpl{
		Cfg:      cfg,
		S3Client: s3Client,
	}

	// ------------------------------------------------------- //

	req := &dto.PresignUploadImageRequest{
		Filename:    "image.png",
		ContentType: "image/png",
	}

	var got dto.S3PresignUploadRequest
	s3Client.PresignUploadImageFunc = func(ctx context.Context, req dto.S3PresignUploadRequest) (dto.S3PresignUploadResponse, error) {
		got = req
		return dto.S3PresignUploadResponse{UploadURL: "http://presigned.url", Key: req.Key}, nil
	}

	// ------------------------------------------------------- //

	ctx := context.Background()
	ctx = ctxuserauth.Set(ctx, &dto.UserAuth{ID: 1, Username: "user1"})

	res, err := u.PresignUpload(ctx, *req)

	// ------------------------------------------------------- //

	require.Nil(t, err)
	require.Equal(t, "image/png", got.ContentType)
	require.NotEmpty(t, got.Key)
	require.Equal(t, "http://presigned.url", res.UploadURL)
	require.Equal(t, got.Key, res.Key)
	require.Contains(t, res.URL, got.Key)
}

func TestImageUsecaseImpl_PresignUpload_Fail_ValidateStruct(t *testing.T) {
	cfg := config.NewConfig()
	u := &imageusecase.ImageUsecaseImpl{
		Cfg: cfg,
	}

	req := &dto.PresignUploadImageRequest{} // invalid request

	res, err := u.PresignUpload(context.Background(), *req)

	require.Equal(t, dto.PresignUploadImageResponse{}, res)
	require.NotNil(t, err)
	var verrs validator.ValidationErrors
	require.ErrorAs(t, err, &verrs)
}

func TestImageUsecaseImpl_PresignUpload_Fail_Presign(t *testing.T) {
	cfg := config.NewConfig()
	s3Client := &mock.S3ClientMock{}

	u := &imageusecase.ImageUsecaseImpl{
		Cfg:      cfg,
		S3Client: s3Client,
	}

	req := &dto.PresignUploadImageRequest{
		Filename:    "image.png",
		ContentType: "image/png",
	}

	s3Client.PresignUploadImageFunc = func(ctx context.Context, req dto.S3PresignUploadRequest) (dto.S3PresignUploadResponse, error) {
		return dto.S3PresignUploadResponse{}, assert.AnError
	}

	ctx := context.Background()
	ctx = ctxuserauth.Set(ctx, &dto.UserAuth{ID: 1, Username: "user1"})

	res, err := u.PresignUpload(ctx, *req)

	require.Equal(t, dto.PresignUploadImageResponse{}, res)
	require.NotNil(t, err)
	require.ErrorIs(t, err, assert.AnError)
}

func TestImageUsecaseImpl_ConfirmUpload_Success(t *testing.T) {
	cfg := config.NewConfig()
	gormDB, mockDB := newFakeDB(t)
	ImageRepository := &mock.ImageRepositoryMock{}
	ImageProducer := &mock.ImageProducerMock{}
	S3Client := &mock.S3ClientMock{}

	u := &imageusecase.ImageUsecaseImpl{
		Cfg:             cfg,
		DB:              gormDB,
		ImageRepository: ImageRepository,
		ImageProducer:   ImageProducer,
		S3Client:        S3Client,
		HashtagUsecase: &mock.HashtagUsecaseMock{
			SyncImageHashtagsFunc: func(ctx context.Context, db *gorm.DB, req dto.SyncImageHashtagsRequest) error {
				return nil
			},
		},
	}

	// ------------------------------------------------------- //

	req := &dto.ConfirmUploadImageRequest{
		Key:     "user1/123_image.png",
		Caption: "my caption",
	}

	S3Client.ObjectExistsFunc = func(ctx context.Context, req dto.S3ObjectExistsRequest) (dto.S3ObjectExistsResponse, error) {
		return dto.S3ObjectExistsResponse{Exists: true}, nil
	}

	ImageRepository.CreateFunc = func(ctx context.Context, db *gorm.DB, entityMoqParam *entity.Image) error {
		entityMoqParam.ID = 100
		return nil
	}

	ImageProducer.SendImageUploadedFunc = func(ctx context.Context, db *gorm.DB, event *dto.ImageUploadedEvent) error {
		return nil
	}
	ImageProducer.SendMentionSyncFunc = func(ctx context.Context, db *gorm.DB, event *dto.MentionSyncEvent) error {
		return nil
	}

	// ------------------------------------------------------- //

	ctx := context.Background()
	ctx = ctxuserauth.Set(ctx, &dto.UserAuth{ID: 1, Username: "user1"})

	mockDB.ExpectBegin()
	mockDB.ExpectCommit()

	res, err := u.ConfirmUpload(ctx, *req)

	// ------------------------------------------------------- //

	expected := dto.ImageResponse{
		ID:        100,
		UserID:    1,
		Caption:   "my caption",
		URL:       cfg.GetAWSBaseEndpoint() + "/image/" + req.Key,
		CreatedAt: time.Time{},
		UpdatedAt: time.Time{},
	}

	require.Equal(t, expected, res)
	require.Nil(t, err)
}

func TestImageUsecaseImpl_ConfirmUpload_Fail_ValidateStruct(t *testing.T) {
	cfg := config.NewConfig()
	gormDB, _ := newFakeDB(t)
	u := &imageusecase.ImageUsecaseImpl{
		Cfg: cfg,
		DB:  gormDB,
	}

	req := &dto.ConfirmUploadImageRequest{} // invalid request

	res, err := u.ConfirmUpload(context.Background(), *req)

	require.Equal(t, dto.ImageResponse{}, res)
	require.NotNil(t, err)
	var verrs validator.ValidationErrors
	require.ErrorAs(t, err, &verrs)
}

func TestImageUsecaseImpl_ConfirmUpload_Fail_ObjectMissing(t *testing.T) {
	cfg := config.NewConfig()
	gormDB, _ := newFakeDB(t)
	S3Client := &mock.S3ClientMock{}

	u := &imageusecase.ImageUsecaseImpl{
		Cfg:      cfg,
		DB:       gormDB,
		S3Client: S3Client,
	}

	req := &dto.ConfirmUploadImageRequest{Key: "user1/123_image.png"}

	S3Client.ObjectExistsFunc = func(ctx context.Context, req dto.S3ObjectExistsRequest) (dto.S3ObjectExistsResponse, error) {
		return dto.S3ObjectExistsResponse{Exists: false}, nil
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 1, Username: "user1"})

	res, err := u.ConfirmUpload(ctx, *req)

	require.Equal(t, dto.ImageResponse{}, res)
	require.NotNil(t, err)
}

func TestImageUsecaseImpl_ConfirmUpload_Fail_ObjectExists(t *testing.T) {
	cfg := config.NewConfig()
	gormDB, _ := newFakeDB(t)
	S3Client := &mock.S3ClientMock{}

	u := &imageusecase.ImageUsecaseImpl{
		Cfg:      cfg,
		DB:       gormDB,
		S3Client: S3Client,
	}

	req := &dto.ConfirmUploadImageRequest{Key: "user1/123_image.png"}

	S3Client.ObjectExistsFunc = func(ctx context.Context, req dto.S3ObjectExistsRequest) (dto.S3ObjectExistsResponse, error) {
		return dto.S3ObjectExistsResponse{}, assert.AnError
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 1, Username: "user1"})

	res, err := u.ConfirmUpload(ctx, *req)

	require.Equal(t, dto.ImageResponse{}, res)
	require.NotNil(t, err)
	require.ErrorIs(t, err, assert.AnError)
}

func TestImageUsecaseImpl_ConfirmUpload_Fail_Create(t *testing.T) {
	cfg := config.NewConfig()
	gormDB, mockDB := newFakeDB(t)
	ImageRepository := &mock.ImageRepositoryMock{}
	S3Client := &mock.S3ClientMock{}

	u := &imageusecase.ImageUsecaseImpl{
		Cfg:             cfg,
		DB:              gormDB,
		ImageRepository: ImageRepository,
		S3Client:        S3Client,
	}

	req := &dto.ConfirmUploadImageRequest{Key: "user1/123_image.png"}

	S3Client.ObjectExistsFunc = func(ctx context.Context, req dto.S3ObjectExistsRequest) (dto.S3ObjectExistsResponse, error) {
		return dto.S3ObjectExistsResponse{Exists: true}, nil
	}

	ImageRepository.CreateFunc = func(ctx context.Context, db *gorm.DB, entityMoqParam *entity.Image) error {
		return assert.AnError
	}

	ctx := context.Background()
	ctx = ctxuserauth.Set(ctx, &dto.UserAuth{ID: 1, Username: "user1"})

	mockDB.ExpectBegin()
	mockDB.ExpectRollback()

	res, err := u.ConfirmUpload(ctx, *req)

	require.Equal(t, dto.ImageResponse{}, res)
	require.NotNil(t, err)
	require.ErrorIs(t, err, assert.AnError)
}

func TestImageUsecaseImpl_ConfirmUpload_Fail_Send(t *testing.T) {
	cfg := config.NewConfig()
	gormDB, mockDB := newFakeDB(t)
	ImageRepository := &mock.ImageRepositoryMock{}
	ImageProducer := &mock.ImageProducerMock{}
	S3Client := &mock.S3ClientMock{}

	u := &imageusecase.ImageUsecaseImpl{
		Cfg:             cfg,
		DB:              gormDB,
		ImageRepository: ImageRepository,
		ImageProducer:   ImageProducer,
		S3Client:        S3Client,
		HashtagUsecase: &mock.HashtagUsecaseMock{
			SyncImageHashtagsFunc: func(ctx context.Context, db *gorm.DB, req dto.SyncImageHashtagsRequest) error {
				return nil
			},
		},
	}

	req := &dto.ConfirmUploadImageRequest{Key: "user1/123_image.png"}

	S3Client.ObjectExistsFunc = func(ctx context.Context, req dto.S3ObjectExistsRequest) (dto.S3ObjectExistsResponse, error) {
		return dto.S3ObjectExistsResponse{Exists: true}, nil
	}

	ImageRepository.CreateFunc = func(ctx context.Context, db *gorm.DB, entityMoqParam *entity.Image) error {
		return nil
	}

	ImageProducer.SendImageUploadedFunc = func(ctx context.Context, db *gorm.DB, event *dto.ImageUploadedEvent) error {
		return assert.AnError
	}

	ctx := context.Background()
	ctx = ctxuserauth.Set(ctx, &dto.UserAuth{ID: 1, Username: "user1"})

	mockDB.ExpectBegin()
	mockDB.ExpectRollback()

	res, err := u.ConfirmUpload(ctx, *req)

	require.Equal(t, dto.ImageResponse{}, res)
	require.NotNil(t, err)
	require.ErrorIs(t, err, assert.AnError)
}

func TestImageUsecaseImpl_ConfirmUpload_RejectsKeyNotOwnedByCaller(t *testing.T) {
	cfg := config.NewConfig()
	s3Client := &mock.S3ClientMock{}

	u := &imageusecase.ImageUsecaseImpl{Cfg: cfg, S3Client: s3Client}

	s3Client.ObjectExistsFunc = func(ctx context.Context, req dto.S3ObjectExistsRequest) (dto.S3ObjectExistsResponse, error) {
		return dto.S3ObjectExistsResponse{Exists: true}, nil
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 1, Username: "user1"})
	_, err := u.ConfirmUpload(ctx, dto.ConfirmUploadImageRequest{Key: "user2/1700000000_photo.png"})

	require.Error(t, err)
	assert.Equal(t, http.StatusForbidden, errkit.GetHTTPError(err).HTTPCode)
}

func TestImageUsecaseImpl_PresignUpload_RejectsNonImageContentType(t *testing.T) {
	cfg := config.NewConfig()
	u := &imageusecase.ImageUsecaseImpl{Cfg: cfg, S3Client: &mock.S3ClientMock{}}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 1, Username: "user1"})
	_, err := u.PresignUpload(ctx, dto.PresignUploadImageRequest{
		Filename:    "evil.html",
		ContentType: "text/html",
	})

	require.Error(t, err)
	assert.Equal(t, http.StatusBadRequest, errkit.GetHTTPError(err).HTTPCode)
}

func TestImageUsecaseImpl_ConfirmUpload_RejectsOversizedObject(t *testing.T) {
	cfg := config.NewConfig()
	cfg.SetImageMaxUploadBytes(1024)
	s3Client := &mock.S3ClientMock{}

	u := &imageusecase.ImageUsecaseImpl{Cfg: cfg, S3Client: s3Client}
	s3Client.ObjectExistsFunc = func(ctx context.Context, req dto.S3ObjectExistsRequest) (dto.S3ObjectExistsResponse, error) {
		return dto.S3ObjectExistsResponse{Exists: true, Size: 4096}, nil
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 1, Username: "user1"})
	_, err := u.ConfirmUpload(ctx, dto.ConfirmUploadImageRequest{Key: "user1/1700000000_photo.png"})

	require.Error(t, err)
	assert.Equal(t, http.StatusBadRequest, errkit.GetHTTPError(err).HTTPCode)
}

func TestImageUsecaseImpl_ConfirmUpload_RejectsKeyUnderPrefixShapedUsername(t *testing.T) {
	cfg := config.NewConfig()
	s3Client := &mock.S3ClientMock{}

	u := &imageusecase.ImageUsecaseImpl{Cfg: cfg, S3Client: s3Client}

	s3Client.ObjectExistsFunc = func(ctx context.Context, req dto.S3ObjectExistsRequest) (dto.S3ObjectExistsResponse, error) {
		return dto.S3ObjectExistsResponse{Exists: true}, nil
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 1, Username: "vic"})
	_, err := u.ConfirmUpload(ctx, dto.ConfirmUploadImageRequest{Key: "victim/1700000000_photo.png"})

	require.Error(t, err)
	assert.Equal(t, http.StatusForbidden, errkit.GetHTTPError(err).HTTPCode)
}

func TestImageUsecaseImpl_ConfirmUpload_RejectsDotSegmentKey(t *testing.T) {
	cfg := config.NewConfig()
	s3Client := &mock.S3ClientMock{}

	u := &imageusecase.ImageUsecaseImpl{Cfg: cfg, S3Client: s3Client}

	s3Client.ObjectExistsFunc = func(ctx context.Context, req dto.S3ObjectExistsRequest) (dto.S3ObjectExistsResponse, error) {
		return dto.S3ObjectExistsResponse{Exists: true}, nil
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 1, Username: "user1"})
	_, err := u.ConfirmUpload(ctx, dto.ConfirmUploadImageRequest{Key: "user1/../user2/1700000000_photo.png"})

	require.Error(t, err)
	assert.Equal(t, http.StatusForbidden, errkit.GetHTTPError(err).HTTPCode)
}

func TestImageUsecaseImpl_ConfirmUpload_ReturnsExistingImageOnDuplicateKey(t *testing.T) {
	cfg := config.NewConfig()
	gormDB, mockDB := newFakeDB(t)
	ImageRepository := &mock.ImageRepositoryMock{}
	ImageProducer := &mock.ImageProducerMock{}
	S3Client := &mock.S3ClientMock{}

	u := &imageusecase.ImageUsecaseImpl{
		Cfg:             cfg,
		DB:              gormDB,
		ImageRepository: ImageRepository,
		ImageProducer:   ImageProducer,
		S3Client:        S3Client,
		HashtagUsecase: &mock.HashtagUsecaseMock{
			SyncImageHashtagsFunc: func(ctx context.Context, db *gorm.DB, req dto.SyncImageHashtagsRequest) error {
				return nil
			},
		},
	}

	// ------------------------------------------------------- //

	req := &dto.ConfirmUploadImageRequest{
		Key:     "user1/123_image.png",
		Caption: "my caption",
	}
	url := cfg.GetAWSBaseEndpoint() + "/image/" + req.Key

	S3Client.ObjectExistsFunc = func(ctx context.Context, req dto.S3ObjectExistsRequest) (dto.S3ObjectExistsResponse, error) {
		return dto.S3ObjectExistsResponse{Exists: true}, nil
	}

	ImageRepository.CreateFunc = func(ctx context.Context, db *gorm.DB, entityMoqParam *entity.Image) error {
		return gorm.ErrDuplicatedKey
	}

	ImageProducer.SendImageUploadedFunc = func(ctx context.Context, db *gorm.DB, event *dto.ImageUploadedEvent) error {
		t.Error("upload event must not be emitted for a repeat confirm")
		return nil
	}

	// ------------------------------------------------------- //

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 1, Username: "user1"})

	mockDB.ExpectBegin()
	mockDB.ExpectRollback()
	mockDB.ExpectQuery(`SELECT \* FROM "images" WHERE .*url = \$1.*`).
		WithArgs(url, 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "url"}).AddRow(100, 1, url))

	res, err := u.ConfirmUpload(ctx, *req)

	// ------------------------------------------------------- //

	require.NoError(t, err)
	require.Equal(t, int64(100), res.ID)
	require.Equal(t, url, res.URL)
}

func TestImageUsecaseImpl_ConfirmUpload_RejectsOverlongCaption(t *testing.T) {
	cfg := config.NewConfig()
	u := &imageusecase.ImageUsecaseImpl{Cfg: cfg}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 1, Username: "user1"})
	_, err := u.ConfirmUpload(ctx, dto.ConfirmUploadImageRequest{
		Key:     "user1/123_image.png",
		Caption: strings.Repeat("a", 2201),
	})

	require.Error(t, err)
	assert.Equal(t, http.StatusBadRequest, errkit.GetHTTPError(err).HTTPCode)
}

func TestImageUsecaseImpl_PresignUpload_RejectsDeclaredSizeOverCap(t *testing.T) {
	cfg := config.NewConfig()
	cfg.SetImageMaxUploadBytes(1024)
	s3Client := &mock.S3ClientMock{}

	u := &imageusecase.ImageUsecaseImpl{Cfg: cfg, S3Client: s3Client}

	s3Client.PresignUploadImageFunc = func(ctx context.Context, req dto.S3PresignUploadRequest) (dto.S3PresignUploadResponse, error) {
		t.Error("presign must not run for an over-cap declared size")
		return dto.S3PresignUploadResponse{}, nil
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 1, Username: "user1"})
	_, err := u.PresignUpload(ctx, dto.PresignUploadImageRequest{
		Filename:    "photo.png",
		ContentType: "image/png",
		Size:        4096,
	})

	require.Error(t, err)
	assert.Equal(t, http.StatusBadRequest, errkit.GetHTTPError(err).HTTPCode)
}

func TestImageUsecaseImpl_PresignUpload_SignsDeclaredSize(t *testing.T) {
	cfg := config.NewConfig()
	s3Client := &mock.S3ClientMock{}

	u := &imageusecase.ImageUsecaseImpl{Cfg: cfg, S3Client: s3Client}

	var got dto.S3PresignUploadRequest
	s3Client.PresignUploadImageFunc = func(ctx context.Context, req dto.S3PresignUploadRequest) (dto.S3PresignUploadResponse, error) {
		got = req
		return dto.S3PresignUploadResponse{UploadURL: "http://presigned.url", Key: req.Key}, nil
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 1, Username: "user1"})
	_, err := u.PresignUpload(ctx, dto.PresignUploadImageRequest{
		Filename:    "photo.png",
		ContentType: "image/png",
		Size:        1234,
	})

	require.NoError(t, err)
	require.Equal(t, int64(1234), got.ContentLength)
}

func TestImageUsecaseImpl_PresignUpload_SanitisesFilename(t *testing.T) {
	cfg := config.NewConfig()
	s3Client := &mock.S3ClientMock{}

	u := &imageusecase.ImageUsecaseImpl{Cfg: cfg, S3Client: s3Client}

	var got dto.S3PresignUploadRequest
	s3Client.PresignUploadImageFunc = func(ctx context.Context, req dto.S3PresignUploadRequest) (dto.S3PresignUploadResponse, error) {
		got = req
		return dto.S3PresignUploadResponse{UploadURL: "http://presigned.url", Key: req.Key}, nil
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 1, Username: "user1"})
	_, err := u.PresignUpload(ctx, dto.PresignUploadImageRequest{
		Filename:    "../../other_user/secret.png",
		ContentType: "image/png",
	})

	require.NoError(t, err)
	require.Equal(t, "user1", strings.Split(got.Key, "/")[0])
	require.Equal(t, 2, len(strings.Split(got.Key, "/")))
	require.NotContains(t, got.Key, "..")
}
