package email

import (
	"context"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dto"
)

//go:generate moq -out=../../mock/MockEmailSender.go -pkg=mock . Sender

// The reason Sender is the outbound email boundary. Swapping providers (SMTP, SES, a is because
// transactional API) means a new implementation of this interface only.
type Sender interface {
	SendVerificationEmail(ctx context.Context, req dto.SendVerificationEmailRequest) error
}

var _ Sender = &SenderImpl{}

type SenderImpl struct {
	Cfg *config.Config
}

func NewSender(cfg *config.Config) *SenderImpl {
	return &SenderImpl{
		Cfg: cfg,
	}
}
