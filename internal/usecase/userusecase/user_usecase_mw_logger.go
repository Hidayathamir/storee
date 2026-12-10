package userusecase

import (
	"context"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/telemetry"
	"github.com/sirupsen/logrus"
)

var _ UserUsecase = &UserUsecaseMwLogger{}

type UserUsecaseMwLogger struct {
	Next UserUsecase
}

func NewUserUsecaseMwLogger(next UserUsecase) *UserUsecaseMwLogger {
	return &UserUsecaseMwLogger{
		Next: next,
	}
}

func (u *UserUsecaseMwLogger) Follow(ctx context.Context, req dto.FollowUserRequest) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := u.Next.Follow(ctx, req)
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"req": req,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (u *UserUsecaseMwLogger) Create(ctx context.Context, req dto.RegisterUserRequest) (dto.UserResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.Create(ctx, req)
	telemetry.RecordError(span, err)

	// The password never leaves this process in cleartext, including via logs.
	reqForLog := req
	reqForLog.Password = ""

	fields := logrus.Fields{
		"req": reqForLog,
		"res": res,
	}
	logkit.LogMw(ctx, fields, err)

	return res, err
}

func (u *UserUsecaseMwLogger) VerifyEmail(ctx context.Context, req dto.VerifyEmailRequest) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := u.Next.VerifyEmail(ctx, req)
	telemetry.RecordError(span, err)

	// The token is a live credential: it is forwarded to local log files and to
	// the OTLP backend, so it is blanked before logging.
	reqForLog := req
	reqForLog.Token = ""

	fields := logrus.Fields{
		"req": reqForLog,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (u *UserUsecaseMwLogger) SendEmailVerification(ctx context.Context, req dto.EmailVerificationEvent) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := u.Next.SendEmailVerification(ctx, req)
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"req": req,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (u *UserUsecaseMwLogger) Current(ctx context.Context, req dto.GetUserRequest) (dto.UserResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.Current(ctx, req)
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"req": req,
		"res": res,
	}
	logkit.LogMw(ctx, fields, err)

	return res, err
}

func (u *UserUsecaseMwLogger) GetProfile(ctx context.Context, req dto.GetProfileRequest) (dto.ProfileResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.GetProfile(ctx, req)
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"req": req,
		"res": res,
	}
	logkit.LogMw(ctx, fields, err)

	return res, err
}

func (u *UserUsecaseMwLogger) GetFollowers(ctx context.Context, req dto.FollowersRequest) (dto.FollowersResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.GetFollowers(ctx, req)
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"req": req,
		"res": res,
	}
	logkit.LogMw(ctx, fields, err)

	return res, err
}

func (u *UserUsecaseMwLogger) GetFollowings(ctx context.Context, req dto.FollowingsRequest) (dto.FollowingsResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.GetFollowings(ctx, req)
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"req": req,
		"res": res,
	}
	logkit.LogMw(ctx, fields, err)

	return res, err
}

func (u *UserUsecaseMwLogger) Unfollow(ctx context.Context, req dto.UnfollowUserRequest) error {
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

func (u *UserUsecaseMwLogger) Login(ctx context.Context, req dto.LoginUserRequest) (dto.UserLoginResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.Login(ctx, req)
	telemetry.RecordError(span, err)

	// The password and the issued bearer token are credentials: they are
	// forwarded to local log files and to the OTLP backend, so both are blanked.
	reqForLog := req
	reqForLog.Password = ""
	resForLog := res
	resForLog.Token = ""

	fields := logrus.Fields{
		"req": reqForLog,
		"res": resForLog,
	}
	logkit.LogMw(ctx, fields, err)

	return res, err
}

func (u *UserUsecaseMwLogger) Update(ctx context.Context, req dto.UpdateUserRequest) (dto.UserResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.Update(ctx, req)
	telemetry.RecordError(span, err)

	// Both the new and the current password are credentials, never log fodder.
	reqForLog := req
	reqForLog.Password = ""
	reqForLog.CurrentPassword = ""

	fields := logrus.Fields{
		"req": reqForLog,
		"res": res,
	}
	logkit.LogMw(ctx, fields, err)

	return res, err
}

func (u *UserUsecaseMwLogger) Verify(ctx context.Context, req dto.VerifyUserRequest) (dto.UserAuth, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.Verify(ctx, req)
	telemetry.RecordError(span, err)

	// The bearer token authorises every request until it expires, so it is
	// blanked instead of being shipped to the log sinks.
	reqForLog := req
	reqForLog.Token = ""

	fields := logrus.Fields{
		"req": reqForLog,
		"res": res,
	}
	logkit.LogMw(ctx, fields, err)

	return res, err
}

func (u *UserUsecaseMwLogger) NotifyUserBeingFollowed(ctx context.Context, req dto.NotifyUserBeingFollowedRequest) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := u.Next.NotifyUserBeingFollowed(ctx, req)
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"req": req,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (u *UserUsecaseMwLogger) BatchUpdateUserFollowStats(ctx context.Context, req dto.BatchUpdateUserFollowStatsRequest) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := u.Next.BatchUpdateUserFollowStats(ctx, req)
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"req": req,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}
