package messaging

import (
	"context"
	"encoding/json"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/usecase/productsearchusecase"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/telemetry"
	"github.com/twmb/franz-go/pkg/kgo"
)

type ProductChangedConsumer struct {
	Usecase productsearchusecase.ProductSearchUsecase
}

func NewProductChangedConsumer(usecase productsearchusecase.ProductSearchUsecase) *ProductChangedConsumer {
	return &ProductChangedConsumer{
		Usecase: usecase,
	}
}

func (c *ProductChangedConsumer) SyncProductSearch(ctx context.Context, record *kgo.Record) error {
	ctx, span := telemetry.StartConsumer(ctx, record)
	defer span.End()

	event := dto.ProductChangedEvent{}
	err := json.Unmarshal(record.Value, &event)
	if err != nil {
		logkit.Logger.WithContext(ctx).WithError(err).Error()
		return errkit.AddFuncName(errkit.WrapNonRetryable(err), "messaging.(*ProductChangedConsumer).SyncProductSearch")
	}

	err = c.Usecase.SyncProduct(ctx, event)
	if err != nil {
		logkit.Logger.WithContext(ctx).WithError(err).Error()
		return errkit.AddFuncName(err, "messaging.(*ProductChangedConsumer).SyncProductSearch")
	}

	return nil
}
