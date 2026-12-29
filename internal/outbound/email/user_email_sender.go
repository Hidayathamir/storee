package email

import (
	"context"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dto"
)

//go:generate moq -out=../../mock/MockEmailUser.go -pkg=mock . UserEmailSender

type UserEmailSender interface {
	SendVerificationEmail(ctx context.Context, req dto.SendVerificationEmailRequest) error
	SendPasswordResetEmail(ctx context.Context, req dto.SendPasswordResetEmailRequest) error
}

var _ UserEmailSender = &UserEmailSenderImpl{}

type UserEmailSenderImpl struct {
	engine *smtpEngine
}

func NewUserEmailSender(cfg *config.Config) *UserEmailSenderImpl {
	return &UserEmailSenderImpl{
		engine: &smtpEngine{
			Cfg: cfg,
		},
	}
}
