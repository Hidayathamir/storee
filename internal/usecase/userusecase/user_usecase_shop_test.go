package userusecase_test

import (
	"context"
	"testing"
	"time"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/internal/mock"
	"github.com/Hidayathamir/storee/internal/usecase/userusecase"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestUserUsecaseImpl_GetShop(t *testing.T) {
	joined := time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)
	for _, banned := range []bool{false, true} {
		gormDB, _ := newFakeDB(t)
		userRepo := &mock.UserRepositoryMock{
			FindByIDFunc: func(_ context.Context, _ *gorm.DB, user *entity.User, id int64) error {
				*user = entity.User{ID: id, Username: "alice", Name: "Alice Store", AvatarURL: "https://cdn.example/a.png", Bio: "Lamps", Email: "alice@example.com", CreatedAt: joined}
				if banned {
					user.BannedAt = &joined
				}
				return nil
			},
			FindShopStatsFunc: func(_ context.Context, _ *gorm.DB, stats *entity.ShopStats, sellerID int64) error {
				require.Equal(t, int64(9), sellerID)
				*stats = entity.ShopStats{ProductCount: 3, FollowerCount: 2, ReviewCount: 4, AverageRating: 4.5}
				return nil
			},
		}
		u := &userusecase.UserUsecaseImpl{DB: gormDB, UserRepository: userRepo}
		got, err := u.GetShop(context.Background(), dto.GetUserRequest{ID: 9})
		require.NoError(t, err)
		if banned {
			require.Equal(t, dto.ShopResponse{SellerProfile: dto.SellerProfile{ID: 9, Username: "alice", Name: "Alice Store", Banned: true}}, got)
			continue
		}
		require.Equal(t, dto.ShopResponse{
			SellerProfile: dto.SellerProfile{ID: 9, Username: "alice", Name: "Alice Store", AvatarURL: "https://cdn.example/a.png"},
			Bio:           "Lamps", JoinedAt: &joined, ProductCount: 3, FollowerCount: 2, ReviewCount: 4, AverageRating: 4.5,
		}, got)
	}
}
