package email

import (
	"context"

	"github.com/Hidayathamir/storee/internal/dto"
)

func (s *UserEmailSenderImpl) SendVerificationEmail(ctx context.Context, req dto.SendVerificationEmailRequest) error {
	return s.engine.SendVerificationEmail(ctx, req)
}

func (s *UserEmailSenderImpl) SendPasswordResetEmail(ctx context.Context, req dto.SendPasswordResetEmailRequest) error {
	return s.engine.SendPasswordResetEmail(ctx, req)
}
