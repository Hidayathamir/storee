package sellerfollowusecase

import (
	"context"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/outbound/repository"
	"gorm.io/gorm"
)

//go:generate moq -out=../../mock/MockUsecaseSellerFollow.go -pkg=mock . SellerFollowUsecase

type SellerFollowUsecase interface {
	Follow(ctx context.Context, req dto.FollowSellerRequest) (dto.SellerFollowResponse, error)
	Unfollow(ctx context.Context, req dto.UnfollowSellerRequest) error
	ListFollowers(ctx context.Context, req dto.ListSellerFollowsRequest) (dto.ListSellerFollowersResponse, error)
	ListFollowing(ctx context.Context, req dto.ListSellerFollowsRequest) (dto.ListSellerFollowingResponse, error)
	GetStatus(ctx context.Context, req dto.GetSellerFollowStatusRequest) (dto.SellerFollowStatusResponse, error)
}

var _ SellerFollowUsecase = &SellerFollowUsecaseImpl{}

type SellerFollowUsecaseImpl struct {
	Config *config.Config
	DB     *gorm.DB

	SellerFollowRepository repository.SellerFollowRepository
	UserRepository         repository.UserRepository
}

func NewSellerFollowUsecase(
	Cfg *config.Config,
	DB *gorm.DB,
	SellerFollowRepository repository.SellerFollowRepository,
	UserRepository repository.UserRepository,
) *SellerFollowUsecaseImpl {
	return &SellerFollowUsecaseImpl{
		Config:                 Cfg,
		DB:                     DB,
		SellerFollowRepository: SellerFollowRepository,
		UserRepository:         UserRepository,
	}
}
