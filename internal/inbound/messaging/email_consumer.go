package messaging

import (
	"context"
	"encoding/json"

	"github.com/Hidayathamir/golang-clean-architecture/internal/dto"
	"github.com/Hidayathamir/golang-clean-architecture/internal/usecase/userusecase"
	"github.com/Hidayathamir/golang-clean-architecture/pkg/errkit"
	"github.com/Hidayathamir/golang-clean-architecture/pkg/logkit"
	"github.com/Hidayathamir/golang-clean-architecture/pkg/telemetry"
	"github.com/twmb/franz-go/pkg/kgo"
)

type EmailConsumer struct {
	Usecase userusecase.UserUsecase
}

func NewEmailConsumer(usecase userusecase.UserUsecase) *EmailConsumer {
	return &EmailConsumer{
		Usecase: usecase,
	}
}

func (c *EmailConsumer) SendVerificationEmail(ctx context.Context, record *kgo.Record) error {
	ctx, span := telemetry.StartConsumer(ctx, record)
	defer span.End()

	event := dto.EmailVerificationEvent{}
	err := json.Unmarshal(record.Value, &event)
	if err != nil {
		logkit.Logger.WithContext(ctx).WithError(err).Error()
		return errkit.AddFuncName(errkit.WrapNonRetryable(err), "messaging.(*EmailConsumer).SendVerificationEmail")
	}

	err = c.Usecase.SendEmailVerification(ctx, event)
	if err != nil {
		logkit.Logger.WithContext(ctx).WithError(err).Error()
		return errkit.AddFuncName(err, "messaging.(*EmailConsumer).SendVerificationEmail")
	}

	return nil
}
