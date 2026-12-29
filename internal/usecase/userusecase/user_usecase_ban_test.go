package userusecase_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/internal/mock"
	"github.com/Hidayathamir/storee/internal/usecase/userusecase"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type banFakes struct {
	Usecase *userusecase.UserUsecaseImpl
	User    *mock.UserRepositoryMock
	Product *mock.ProductRepositoryMock
	Changed *mock.ProductChangedProducerMock
	Cache   *mock.UserCacheMock
}

// newBanUsecase has one stored user, who owns the products 4 and 5.
func newBanUsecase(t *testing.T, user entity.User) banFakes {
	t.Helper()
	gormDB, sqlMockDB := newFakeDB(t)
	sqlMockDB.ExpectBegin()
	sqlMockDB.ExpectCommit()
	f := banFakes{
		User: &mock.UserRepositoryMock{
			FindByIDForUpdateFunc: func(ctx context.Context, db *gorm.DB, got *entity.User, id int64) error {
				if id != user.ID {
					return errkit.SetCode(gorm.ErrRecordNotFound, http.StatusNotFound)
				}
				*got = user
				return nil
			},
			UpdateFunc: func(ctx context.Context, db *gorm.DB, got *entity.User) error { return nil },
		},
		Product: &mock.ProductRepositoryMock{
			ChangeStatusOfSellerFunc: func(ctx context.Context, db *gorm.DB, ids *[]int64, sellerID int64, from string, to string) error {
				*ids = []int64{4, 5}
				return nil
			},
		},
		Changed: &mock.ProductChangedProducerMock{
			SendProductChangedFunc: func(ctx context.Context, db *gorm.DB, event *dto.ProductChangedEvent) error { return nil },
		},
		Cache: newUserCacheMock(t).(*mock.UserCacheMock),
	}
	f.Usecase = &userusecase.UserUsecaseImpl{DB: gormDB, UserRepository: f.User, ProductRepository: f.Product, ProductChangedProducer: f.Changed, UserCache: f.Cache}
	return f
}

func TestUserUsecaseImpl_Ban(t *testing.T) {
	f := newBanUsecase(t, entity.User{ID: 7, TokenVersion: 3})
	require.NoError(t, f.Usecase.Ban(context.Background(), dto.BanUserRequest{AdminID: 1, UserID: 7, Reason: " fraud "}))

	saved := f.User.UpdateCalls()[0].User
	require.WithinDuration(t, time.Now(), *saved.BannedAt, time.Minute)
	require.Equal(t, "fraud", saved.BanReason)
	require.Equal(t, int64(1), *saved.BannedBy)
	require.Equal(t, int64(4), saved.TokenVersion, "all tokens end")
	require.ElementsMatch(t, []string{"banned_at", "ban_reason", "banned_by", "token_version"}, saved.UpdateFields)
	move := f.Product.ChangeStatusOfSellerCalls()[0]
	require.Equal(t, []any{int64(7), entity.ProductStatusActive, entity.ProductStatusBanned}, []any{move.SellerID, move.From, move.To})
	require.Len(t, f.Changed.SendProductChangedCalls(), 2, "the search follows")
	require.Equal(t, int64(4), f.Changed.SendProductChangedCalls()[0].Event.ProductID)
	require.Len(t, f.Cache.DeleteCalls(), 1)
}

func TestUserUsecaseImpl_Ban_Refused(t *testing.T) {
	for name, tc := range map[string]struct {
		user entity.User
		req  dto.BanUserRequest
		code int
	}{
		"an admin":       {entity.User{ID: 7, IsAdmin: true}, dto.BanUserRequest{AdminID: 1, UserID: 7, Reason: "x"}, http.StatusForbidden},
		"already banned": {entity.User{ID: 7, BannedAt: new(time.Now())}, dto.BanUserRequest{AdminID: 1, UserID: 7, Reason: "x"}, http.StatusConflict},
		"no such user":   {entity.User{ID: 7}, dto.BanUserRequest{AdminID: 1, UserID: 8, Reason: "x"}, http.StatusNotFound},
		"no reason":      {entity.User{ID: 7}, dto.BanUserRequest{AdminID: 1, UserID: 7, Reason: "  "}, http.StatusBadRequest},
	} {
		t.Run(name, func(t *testing.T) {
			f := newBanUsecase(t, tc.user)
			err := f.Usecase.Ban(context.Background(), tc.req)
			require.Equal(t, tc.code, errkit.GetHTTPError(err).HTTPCode)
			require.Empty(t, f.User.UpdateCalls())
			require.Empty(t, f.Product.ChangeStatusOfSellerCalls())
		})
	}
}

func TestUserUsecaseImpl_Unban(t *testing.T) {
	f := newBanUsecase(t, entity.User{ID: 7, BannedAt: new(time.Now()), BanReason: "fraud", BannedBy: new(int64(1))})
	require.NoError(t, f.Usecase.Unban(context.Background(), dto.UnbanUserRequest{UserID: 7}))
	saved := f.User.UpdateCalls()[0].User
	require.Nil(t, saved.BannedAt)
	require.Nil(t, saved.BannedBy)
	require.Empty(t, saved.BanReason)
	move := f.Product.ChangeStatusOfSellerCalls()[0]
	require.Equal(t, []string{entity.ProductStatusBanned, entity.ProductStatusActive}, []string{move.From, move.To})

	f = newBanUsecase(t, entity.User{ID: 7})
	require.NoError(t, f.Usecase.Unban(context.Background(), dto.UnbanUserRequest{UserID: 7}), "nothing to do")
	require.Empty(t, f.User.UpdateCalls())
	require.Empty(t, f.Product.ChangeStatusOfSellerCalls())
}

func TestUserUsecaseImpl_ListBanned(t *testing.T) {
	f := newBanUsecase(t, entity.User{})
	f.User.FindBannedFunc = func(ctx context.Context, db *gorm.DB, userList *entity.UserList, beforeID int64, limit int) error {
		require.Equal(t, []int64{9, 2}, []int64{beforeID, int64(limit)})
		*userList = entity.UserList{{ID: 8, Username: "a", BanReason: "fraud"}, {ID: 7}}
		return nil
	}
	res, err := f.Usecase.ListBanned(context.Background(), dto.ListBannedUsersRequest{BeforeID: 9, Limit: 1})
	require.NoError(t, err)
	require.Equal(t, dto.ListBannedUsersResponse{Items: []dto.BannedUserResponse{{ID: 8, Username: "a", Reason: "fraud"}}, HasMore: true}, res)
}

func TestUserUsecaseImpl_Login_Banned(t *testing.T) {
	u, repo := newLoginUsecase(t)
	hash, err := bcrypt.GenerateFromPassword([]byte("password1"), bcrypt.MinCost)
	require.NoError(t, err)
	repo.FindByUsernameFunc = func(ctx context.Context, db *gorm.DB, user *entity.User, username string) error {
		*user = entity.User{ID: 7, Password: string(hash), BannedAt: new(time.Now()), BanReason: "fraud"}
		return nil
	}
	_, err = u.Login(context.Background(), dto.LoginUserRequest{Username: "a", Password: "password1"})
	require.Equal(t, http.StatusForbidden, errkit.GetHTTPError(err).HTTPCode)
	require.Equal(t, "Your account is banned: fraud", errkit.GetHTTPError(err).Message)

	_, err = u.Login(context.Background(), dto.LoginUserRequest{Username: "a", Password: "guess"})
	require.Equal(t, http.StatusUnauthorized, errkit.GetHTTPError(err).HTTPCode, "a stranger does not learn about the ban")
}
