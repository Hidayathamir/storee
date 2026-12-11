package sellerfollowusecase

import (
	"context"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/telemetry"
	"github.com/sirupsen/logrus"
)

var _ SellerFollowUsecase = &SellerFollowUsecaseMwLogger{}

type SellerFollowUsecaseMwLogger struct {
	Next SellerFollowUsecase
}

func NewSellerFollowUsecaseMwLogger(next SellerFollowUsecase) *SellerFollowUsecaseMwLogger {
	return &SellerFollowUsecaseMwLogger{
		Next: next,
	}
}

func (u *SellerFollowUsecaseMwLogger) Follow(ctx context.Context, req dto.FollowSellerRequest) (dto.SellerFollowResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.Follow(ctx, req)
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"req": req,
		"res": res,
	}
	logkit.LogMw(ctx, fields, err)
	return res, err
}

func (u *SellerFollowUsecaseMwLogger) Unfollow(ctx context.Context, req dto.UnfollowSellerRequest) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := u.Next.Unfollow(ctx, req)
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"req": req,
	}
	logkit.LogMw(ctx, fields, err)
	return err
}

func (u *SellerFollowUsecaseMwLogger) ListFollowers(ctx context.Context, req dto.ListSellerFollowsRequest) (dto.ListSellerFollowersResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.ListFollowers(ctx, req)
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"req": req,
		"res": res,
	}
	logkit.LogMw(ctx, fields, err)
	return res, err
}

func (u *SellerFollowUsecaseMwLogger) ListFollowing(ctx context.Context, req dto.ListSellerFollowsRequest) (dto.ListSellerFollowingResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.ListFollowing(ctx, req)
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"req": req,
		"res": res,
	}
	logkit.LogMw(ctx, fields, err)
	return res, err
}

func (u *SellerFollowUsecaseMwLogger) GetStatus(ctx context.Context, req dto.GetSellerFollowStatusRequest) (dto.SellerFollowStatusResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.GetStatus(ctx, req)
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"req": req,
		"res": res,
	}
	logkit.LogMw(ctx, fields, err)
	return res, err
}
