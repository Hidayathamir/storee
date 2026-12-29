package userusecase

import (
	"context"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/outbound/cache"
	"github.com/Hidayathamir/storee/internal/outbound/email"
	"github.com/Hidayathamir/storee/internal/outbound/messaging"
	"github.com/Hidayathamir/storee/internal/outbound/repository"
	"github.com/Hidayathamir/storee/internal/outbound/storage"
	"gorm.io/gorm"
)

//go:generate moq -out=../../mock/MockUsecaseUser.go -pkg=mock . UserUsecase

type UserUsecase interface {
	Verify(ctx context.Context, req dto.VerifyUserRequest) (dto.UserAuth, error)
	Create(ctx context.Context, req dto.RegisterUserRequest) (dto.UserResponse, error)
	VerifyEmail(ctx context.Context, req dto.VerifyEmailRequest) error
	ResendVerification(ctx context.Context, req dto.ResendVerificationRequest) error
	ForgotPassword(ctx context.Context, req dto.ForgotPasswordRequest) error
	SendPasswordReset(ctx context.Context, req dto.PasswordResetEvent) error
	ResetPassword(ctx context.Context, req dto.ResetPasswordRequest) error
	SendEmailVerification(ctx context.Context, req dto.EmailVerificationEvent) error
	Login(ctx context.Context, req dto.LoginUserRequest) (dto.UserLoginResponse, error)
	Logout(ctx context.Context, req dto.LogoutUserRequest) error
	Current(ctx context.Context, req dto.GetUserRequest) (dto.UserResponse, error)
	GetPublic(ctx context.Context, req dto.GetUserRequest) (dto.SellerProfile, error)
	GetShop(ctx context.Context, req dto.GetUserRequest) (dto.ShopResponse, error)
	Ban(ctx context.Context, req dto.BanUserRequest) error
	Unban(ctx context.Context, req dto.UnbanUserRequest) error
	ListBanned(ctx context.Context, req dto.ListBannedUsersRequest) (dto.ListBannedUsersResponse, error)
	Update(ctx context.Context, req dto.UpdateUserRequest) (dto.UserResponse, error)
	UploadAvatar(ctx context.Context, req dto.UploadAvatarRequest) (dto.UserResponse, error)
}

var _ UserUsecase = &UserUsecaseImpl{}

type UserUsecaseImpl struct {
	Config *config.Config
	DB     *gorm.DB

	UserRepository    repository.UserRepository
	ProductRepository repository.ProductRepository

	EmailProducer messaging.EmailProducer

	ProductChangedProducer messaging.ProductChangedProducer

	EmailSender email.UserEmailSender

	UserCache cache.UserCache

	AvatarStorage storage.AvatarStorage
}

func NewUserUsecase(
	Cfg *config.Config,
	DB *gorm.DB,

	UserRepository repository.UserRepository,

	ProductRepository repository.ProductRepository,

	EmailProducer messaging.EmailProducer,

	ProductChangedProducer messaging.ProductChangedProducer,

	EmailSender email.UserEmailSender,

	UserCache cache.UserCache,

	AvatarStorage storage.AvatarStorage,
) *UserUsecaseImpl {
	return &UserUsecaseImpl{
		Config: Cfg,
		DB:     DB,

		UserRepository: UserRepository,

		ProductRepository: ProductRepository,

		EmailProducer: EmailProducer,

		ProductChangedProducer: ProductChangedProducer,

		EmailSender: EmailSender,

		UserCache: UserCache,

		AvatarStorage: AvatarStorage,
	}
}
