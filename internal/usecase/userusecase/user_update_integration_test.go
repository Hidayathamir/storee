package userusecase_test

import (
	"context"
	"testing"
	"time"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/internal/mock"
	"github.com/Hidayathamir/storee/internal/outbound/repository"
	"github.com/Hidayathamir/storee/internal/testkit"
	"github.com/Hidayathamir/storee/internal/usecase/userusecase"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type delayedUserWrite struct {
	repository.UserRepository
	beforeWrite func()
}

func (r delayedUserWrite) Update(ctx context.Context, db *gorm.DB, user *entity.User) error {
	r.beforeWrite()
	return r.UserRepository.Update(ctx, db, user)
}

func TestDelayedUserWritesPostgres(t *testing.T) {
	cfg, db := testkit.DisposableSchema(t)
	require.NoError(t, db.Exec(`CREATE TABLE users (
		id bigint PRIMARY KEY, username text, password text, name text, email text,
		email_verified_at timestamptz, verification_token text, verification_token_expires_at timestamptz,
		verification_sent_at timestamptz, avatar_url text, bio text, token_version bigint, notification_pull_seen_at timestamptz,
		created_at timestamptz, updated_at timestamptz, deleted_at timestamptz)`).Error)
	ctx := context.Background()
	repo := repository.NewUserRepository(cfg)
	current := userusecase.UserUsecaseImpl{Config: cfg, DB: db, UserRepository: repo,
		UserCache: &mock.UserCacheMock{DeleteFunc: func(context.Context, int64) error { return nil }}}
	hash, err := bcrypt.GenerateFromPassword([]byte("old-password"), bcrypt.DefaultCost)
	require.NoError(t, err)
	expires := time.Now().Add(time.Hour)
	for i, operation := range []string{"profile", "verify", "password"} {
		t.Run(operation, func(t *testing.T) {
			id := int64(i + 1)
			user := entity.User{ID: id, Password: string(hash), TokenVersion: 7, Bio: "keep",
				VerificationToken: operation, VerificationTokenExpiresAt: &expires}
			require.NoError(t, repo.Create(ctx, db, &user))
			delayed := current
			delayed.UserRepository = delayedUserWrite{repo, func() {
				_, err := current.Update(ctx, dto.UpdateUserRequest{ID: id, CurrentPassword: "old-password", Password: "new-password"})
				require.NoError(t, err)
			}}
			switch operation {
			case "profile":
				_, err := delayed.Update(ctx, dto.UpdateUserRequest{ID: id, Name: "edited"})
				require.NoError(t, err)
			case "verify":
				require.NoError(t, delayed.VerifyEmail(ctx, dto.VerifyEmailRequest{Token: operation}))
			case "password":
				_, err := delayed.Update(ctx, dto.UpdateUserRequest{ID: id, CurrentPassword: "old-password", Password: "late-password"})
				require.Error(t, err)
			}
			var saved entity.User
			require.NoError(t, repo.FindByID(ctx, db, &saved, id))
			require.NoError(t, saved.ValidatePassword("new-password"))
			require.Error(t, saved.ValidatePassword("old-password"))
			require.Equal(t, int64(8), saved.TokenVersion)
			require.Equal(t, "keep", saved.Bio)
			require.Equal(t, operation == "verify", saved.IsEmailVerified())
			if operation == "profile" {
				require.Equal(t, "edited", saved.Name)
			}
		})
	}
}
