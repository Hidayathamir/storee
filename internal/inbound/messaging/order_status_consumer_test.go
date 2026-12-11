package messaging_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/internal/inbound/messaging"
	"github.com/Hidayathamir/storee/internal/mock"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/twmb/franz-go/pkg/kgo"
)

func TestOrderStatusConsumer_SendOrderStatus_ValidEvent(t *testing.T) {
	logkit.SetLogger(logrus.New())

	usecase := &mock.NotificationUsecaseMock{}
	var got dto.OrderStatusEvent
	usecase.RecordFunc = func(ctx context.Context, req dto.OrderStatusEvent) error {
		got = req
		return nil
	}
	consumer := messaging.NewOrderStatusConsumer(usecase)

	payload, err := json.Marshal(dto.OrderStatusEvent{UserID: 7, OrderID: 99, Status: entity.OrderStatusShipped, TrackingNumber: "TRK-1"})
	require.NoError(t, err)

	err = consumer.SendOrderStatus(context.Background(), &kgo.Record{Value: payload})
	require.NoError(t, err)
	require.Equal(t, int64(7), got.UserID)
	require.Equal(t, int64(99), got.OrderID)
	require.Equal(t, "TRK-1", got.TrackingNumber)
}

func TestOrderStatusConsumer_SendOrderStatus_MalformedJSONIsNonRetryable(t *testing.T) {
	logkit.SetLogger(logrus.New())

	usecase := &mock.NotificationUsecaseMock{}
	usecase.RecordFunc = func(ctx context.Context, req dto.OrderStatusEvent) error {
		t.Fatal("malformed payload must not reach the usecase")
		return nil
	}
	consumer := messaging.NewOrderStatusConsumer(usecase)

	err := consumer.SendOrderStatus(context.Background(), &kgo.Record{Value: []byte("{not json")})
	require.Error(t, err)
	assert.True(t, errkit.IsNonRetryable(err))
}

func TestOrderStatusConsumer_SendOrderStatus_UsecaseErrorPropagatesRetryable(t *testing.T) {
	logkit.SetLogger(logrus.New())

	usecase := &mock.NotificationUsecaseMock{}
	usecase.RecordFunc = func(ctx context.Context, req dto.OrderStatusEvent) error {
		return errkit.AddFuncName(errkit.SetCode(errkit.WrapNonRetryable(errors.New("invalid")), 400), "messaging_test.TestOrderStatusConsumer_SendOrderStatus_UsecaseErrorPropagatesRetryable")
	}
	consumer := messaging.NewOrderStatusConsumer(usecase)

	payload, err := json.Marshal(dto.OrderStatusEvent{UserID: 7, OrderID: 99, Status: "cancelled"})
	require.NoError(t, err)

	err = consumer.SendOrderStatus(context.Background(), &kgo.Record{Value: payload})
	require.Error(t, err)
	assert.True(t, errkit.IsNonRetryable(err), "validation errors from Record must stay non-retryable through the consumer")
}
