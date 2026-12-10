package userusecase_test

import (
	"testing"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/mock"
	"github.com/Hidayathamir/storee/internal/outbound/cache"
	"github.com/Hidayathamir/storee/internal/outbound/email"
	"github.com/Hidayathamir/storee/internal/outbound/messaging"
	"github.com/Hidayathamir/storee/internal/outbound/repository"
	"github.com/Hidayathamir/storee/internal/usecase/userusecase"
	"github.com/stretchr/testify/require"
)

func TestNewUserUsecase(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	var DB = gormDB
	var Config = config.NewConfig()

	var UserRepository repository.UserRepository = &mock.UserRepositoryMock{}

	var EmailProducer messaging.EmailProducer = &mock.EmailProducerMock{}

	var EmailSender email.Sender = &mock.SenderMock{}
	var UserCache cache.UserCache = &mock.UserCacheMock{}

	u := userusecase.NewUserUsecase(Config, DB, UserRepository, EmailProducer, EmailSender, UserCache)

	require.NotEmpty(t, u)
}
