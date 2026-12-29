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

func (u *UserUsecaseMwLogger) Create(ctx context.Context, req dto.RegisterUserRequest) (dto.UserResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.Create(ctx, req)
	telemetry.RecordError(span, err)

	reqForLog := req
	reqForLog.Password = ""

	fields := logrus.Fields{
		"req": reqForLog,
		"res": res,
	}
	logkit.LogMw(ctx, fields, err)

	return res, err
}

func (u *UserUsecaseMwLogger) ResendVerification(ctx context.Context, req dto.ResendVerificationRequest) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()
	err := u.Next.ResendVerification(ctx, req)
	telemetry.RecordError(span, err)
	logkit.LogMw(ctx, logrus.Fields{}, err)
	return err
}

func (u *UserUsecaseMwLogger) ForgotPassword(ctx context.Context, req dto.ForgotPasswordRequest) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()
	err := u.Next.ForgotPassword(ctx, req)
	telemetry.RecordError(span, err)
	logkit.LogMw(ctx, logrus.Fields{}, err)
	return err
}

func (u *UserUsecaseMwLogger) SendPasswordReset(ctx context.Context, req dto.PasswordResetEvent) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()
	err := u.Next.SendPasswordReset(ctx, req)
	telemetry.RecordError(span, err)
	logkit.LogMw(ctx, logrus.Fields{"req": req}, err)
	return err
}

func (u *UserUsecaseMwLogger) ResetPassword(ctx context.Context, req dto.ResetPasswordRequest) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()
	err := u.Next.ResetPassword(ctx, req)
	telemetry.RecordError(span, err)
	logkit.LogMw(ctx, logrus.Fields{}, err)
	return err
}

func (u *UserUsecaseMwLogger) VerifyEmail(ctx context.Context, req dto.VerifyEmailRequest) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := u.Next.VerifyEmail(ctx, req)
	telemetry.RecordError(span, err)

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

func (u *UserUsecaseMwLogger) GetPublic(ctx context.Context, req dto.GetUserRequest) (dto.SellerProfile, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.GetPublic(ctx, req)
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"req": req,
		"res": res,
	}
	logkit.LogMw(ctx, fields, err)

	return res, err
}

func (u *UserUsecaseMwLogger) GetShop(ctx context.Context, req dto.GetUserRequest) (dto.ShopResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.GetShop(ctx, req)
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"req": req,
		"res": res,
	}
	logkit.LogMw(ctx, fields, err)

	return res, err
}

func (u *UserUsecaseMwLogger) Login(ctx context.Context, req dto.LoginUserRequest) (dto.UserLoginResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.Login(ctx, req)
	telemetry.RecordError(span, err)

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

func (u *UserUsecaseMwLogger) Logout(ctx context.Context, req dto.LogoutUserRequest) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := u.Next.Logout(ctx, req)
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"req": req,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (u *UserUsecaseMwLogger) Update(ctx context.Context, req dto.UpdateUserRequest) (dto.UserResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.Update(ctx, req)
	telemetry.RecordError(span, err)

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

func (u *UserUsecaseMwLogger) UploadAvatar(ctx context.Context, req dto.UploadAvatarRequest) (dto.UserResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.UploadAvatar(ctx, req)
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"user_id":      req.UserID,
		"filename":     req.Filename,
		"content_type": req.ContentType,
		"size":         req.Size,
		"res":          res,
	}
	logkit.LogMw(ctx, fields, err)

	return res, err
}

func (u *UserUsecaseMwLogger) Verify(ctx context.Context, req dto.VerifyUserRequest) (dto.UserAuth, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.Verify(ctx, req)
	telemetry.RecordError(span, err)

	reqForLog := req
	reqForLog.Token = ""

	fields := logrus.Fields{
		"req": reqForLog,
		"res": res,
	}
	logkit.LogMw(ctx, fields, err)

	return res, err
}

func (u *UserUsecaseMwLogger) Ban(ctx context.Context, req dto.BanUserRequest) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := u.Next.Ban(ctx, req)
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"req": req,
	}
	logkit.LogMw(ctx, fields, err)
	return err
}

func (u *UserUsecaseMwLogger) Unban(ctx context.Context, req dto.UnbanUserRequest) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := u.Next.Unban(ctx, req)
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"req": req,
	}
	logkit.LogMw(ctx, fields, err)
	return err
}

func (u *UserUsecaseMwLogger) ListBanned(ctx context.Context, req dto.ListBannedUsersRequest) (dto.ListBannedUsersResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.ListBanned(ctx, req)
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"count": len(res.Items),
	}
	logkit.LogMw(ctx, fields, err)
	return res, err
}
