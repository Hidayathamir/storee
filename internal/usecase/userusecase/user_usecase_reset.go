package userusecase

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/constant/column"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/validatorkit"
	"gorm.io/gorm"
)

const (
	passwordResetTTL = time.Hour
	passwordResetGap = time.Minute
)

// ForgotPassword sends a link by email, at most one per minute. It never tells whether
// the email belongs to a user.
func (u *UserUsecaseImpl) ForgotPassword(ctx context.Context, req dto.ForgotPasswordRequest) error {
	const site = "userusecase.(*UserUsecaseImpl).ForgotPassword"
	if err := validatorkit.Validate.Struct(&req); err != nil {
		return errkit.AddFuncName(errkit.SetCode(err, http.StatusBadRequest), site)
	}
	if !u.Config.GetKafkaProducerEnabled() {
		return errkit.AddFuncName(errkit.SetCode(errors.New("email delivery disabled"), http.StatusServiceUnavailable), site)
	}
	err := u.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		user := entity.User{}
		if err := u.UserRepository.FindByEmailForUpdate(ctx, tx, &user, req.Email); err != nil {
			if errkit.GetHTTPError(err).HTTPCode == http.StatusNotFound {
				return nil
			}
			return errkit.AddFuncName(err, site)
		}
		now := time.Now()
		if user.PasswordResetSentAt != nil && user.PasswordResetSentAt.After(now.Add(-passwordResetGap)) {
			return nil
		}
		user.PasswordResetSentAt = &now
		user.UpdateFields = []string{column.PasswordResetSentAt.Str()}
		if err := u.UserRepository.Update(ctx, tx, &user); err != nil {
			return errkit.AddFuncName(err, site)
		}
		event := dto.PasswordResetEvent{UserID: user.ID, ExpiresAt: now.Add(passwordResetTTL).Unix()}
		if err := u.EmailProducer.SendPasswordResetEmail(ctx, tx, &event); err != nil {
			return errkit.AddFuncName(err, site)
		}
		return nil
	})
	if err != nil {
		return errkit.AddFuncName(err, site)
	}
	return nil
}

// SendPasswordReset makes the link and sends it.
func (u *UserUsecaseImpl) SendPasswordReset(ctx context.Context, req dto.PasswordResetEvent) error {
	const site = "userusecase.(*UserUsecaseImpl).SendPasswordReset"
	if err := validatorkit.Validate.Struct(&req); err != nil {
		return errkit.AddFuncName(errkit.WrapNonRetryable(errkit.SetCode(err, http.StatusBadRequest)), site)
	}
	user := entity.User{}
	if err := u.UserRepository.FindByID(ctx, u.DB, &user, req.UserID); err != nil {
		if errkit.GetHTTPError(err).HTTPCode == http.StatusNotFound {
			err = errkit.WrapNonRetryable(err)
		}
		return errkit.AddFuncName(err, site)
	}
	err := u.EmailSender.SendPasswordResetEmail(ctx, dto.SendPasswordResetEmailRequest{
		To:       user.Email,
		Name:     user.Name,
		Username: user.Username,
		Token:    u.passwordResetToken(user, req.ExpiresAt),
	})
	if err != nil {
		return errkit.AddFuncName(err, site)
	}
	return nil
}

// ResetPassword sets the new password and signs the user out everywhere.
func (u *UserUsecaseImpl) ResetPassword(ctx context.Context, req dto.ResetPasswordRequest) error {
	const site = "userusecase.(*UserUsecaseImpl).ResetPassword"
	if err := validatorkit.Validate.Struct(&req); err != nil {
		return errkit.AddFuncName(errkit.SetCode(err, http.StatusBadRequest), site)
	}
	const message = "this link is expired or was used already"
	invalid := errkit.SetMessage(errkit.SetCode(errors.New(message), http.StatusBadRequest), message)

	id, rest, _ := strings.Cut(req.Token, ".")
	expiry, _, _ := strings.Cut(rest, ".")
	userID, idErr := strconv.ParseInt(id, 10, 64)
	expiresAt, expiryErr := strconv.ParseInt(expiry, 10, 64)
	if idErr != nil || expiryErr != nil || time.Now().Unix() >= expiresAt {
		return errkit.AddFuncName(invalid, site)
	}
	user := entity.User{}
	if err := u.UserRepository.FindByID(ctx, u.DB, &user, userID); err != nil {
		if errkit.GetHTTPError(err).HTTPCode == http.StatusNotFound {
			err = invalid
		}
		return errkit.AddFuncName(err, site)
	}
	if !hmac.Equal([]byte(req.Token), []byte(u.passwordResetToken(user, expiresAt))) {
		return errkit.AddFuncName(invalid, site)
	}
	password, err := hashPassword(req.Password)
	if err != nil {
		return errkit.AddFuncName(err, site)
	}
	expected := user.TokenVersion
	user.Password = string(password)
	user.TokenVersion++
	user.ExpectedTokenVersion = &expected
	user.UpdateFields = []string{column.Password.Str(), column.TokenVersion.Str()}
	if err := u.UserRepository.Update(ctx, u.DB, &user); err != nil {
		return errkit.AddFuncName(err, site)
	}
	logkit.LogIfErr(u.UserCache.Delete(ctx, user.ID))
	return nil
}

// passwordResetToken signs the user, the end time, the email and the password hash. A
// new password or a new email therefore ends every link from before.
func (u *UserUsecaseImpl) passwordResetToken(user entity.User, expiresAt int64) string {
	mac := hmac.New(sha256.New, []byte(u.Config.GetAuthJWTSecret()))
	_, _ = fmt.Fprintf(mac, "password-reset\x00%d\x00%d\x00%s\x00%s", user.ID, expiresAt, user.Email, user.Password)
	return fmt.Sprintf("%d.%d.%s", user.ID, expiresAt, base64.RawURLEncoding.EncodeToString(mac.Sum(nil)))
}
