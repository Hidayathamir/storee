package userusecase_test

import (
	"testing"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/mock"
	"github.com/Hidayathamir/storee/internal/outbound/cache"
	"github.com/Hidayathamir/storee/internal/outbound/email"
	"github.com/Hidayathamir/storee/internal/outbound/messaging"
	"github.com/Hidayathamir/storee/internal/outbound/repository"
	"github.com/Hidayathamir/storee/internal/outbound/storage"
	"github.com/Hidayathamir/storee/internal/usecase/notifusecase"
	"github.com/Hidayathamir/storee/internal/usecase/userusecase"
	"github.com/stretchr/testify/require"
)

func TestNewUserUsecase(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	var DB = gormDB
	var Config = config.NewConfig()

	var UserRepository repository.UserRepository = &mock.UserRepositoryMock{}
	var UserStatRepository repository.UserStatRepository = &mock.UserStatRepositoryMock{}
	var FollowRepository repository.FollowRepository = &mock.FollowRepositoryMock{}

	var UserProducer messaging.UserProducer = &mock.UserProducerMock{}
	var NotifProducer messaging.NotifProducer = &mock.NotifProducerMock{}
	var EmailProducer messaging.EmailProducer = &mock.EmailProducerMock{}

	var S3Client storage.S3Client = &mock.S3ClientMock{}
	var EmailSender email.Sender = &mock.SenderMock{}
	var UserCache cache.UserCache = &mock.UserCacheMock{}
	var NotifUsecase notifusecase.NotifUsecase = &mock.NotifUsecaseMock{}

	u := userusecase.NewUserUsecase(Config, DB, UserRepository, UserStatRepository, FollowRepository, UserProducer, NotifProducer, EmailProducer, S3Client, EmailSender, UserCache, NotifUsecase)

	require.NotEmpty(t, u)
}
