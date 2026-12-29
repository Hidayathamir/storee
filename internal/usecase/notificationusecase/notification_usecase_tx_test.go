package notificationusecase_test

import (
	"context"
	"errors"
	"testing"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/ctx/ctxtx"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

// TestNotificationUsecaseImpl_Record_JoinsCtxTx proves Record resolves its
// DB through ctxtx so the insert joins the de-dup transaction carried by
// ctx. On the old code it passed the bare u.DB, so the write committed
// outside the tx and a rollback could not undo it (RED before the port).
func TestNotificationUsecaseImpl_Record_JoinsCtxTx(t *testing.T) {
	f := newNotificationUsecase(t)

	tx := &gorm.DB{}
	joinedTx := false
	f.Notification.CreateFunc = func(_ context.Context, db *gorm.DB, notification *entity.Notification) error {
		joinedTx = db == tx
		notification.ID = 11
		return nil
	}

	ctx := ctxtx.WithTx(context.Background(), tx)
	err := f.Usecase.Record(ctx, dto.OrderStatusEvent{UserID: 7, OrderID: 99, Status: entity.OrderStatusPaid})
	require.NoError(t, err)
	assert.True(t, joinedTx, "Record must write via ctxtx.DB(ctx, u.DB) so it joins the de-dup tx")
}

func TestNotificationUsecaseImpl_Record_NoCtxTxFallsBackToBareDB(t *testing.T) {
	f := newNotificationUsecase(t)

	usedBare := false
	f.Notification.CreateFunc = func(_ context.Context, db *gorm.DB, notification *entity.Notification) error {
		usedBare = db == f.Usecase.DB
		notification.ID = 11
		return nil
	}

	err := f.Usecase.Record(context.Background(), dto.OrderStatusEvent{UserID: 7, OrderID: 99, Status: entity.OrderStatusPaid})
	require.NoError(t, err)
	assert.True(t, usedBare, "without a ctx tx, Record keeps today's bare u.DB behaviour")
}

func TestNotificationUsecaseImpl_Record_SignalsAfterCommit(t *testing.T) {
	f := newNotificationUsecase(t)
	event := dto.OrderStatusEvent{UserID: 7, OrderID: 99, Status: entity.OrderStatusPaid}

	ctx := ctxtx.WithTx(context.Background(), &gorm.DB{})
	require.NoError(t, f.Usecase.Record(ctx, event))
	require.Empty(t, f.Publisher.PublishCreatedCalls(), "the page cannot see the row before the commit")
	ctxtx.RunAfterCommitHooks(ctx)
	require.Len(t, f.Publisher.PublishCreatedCalls(), 1)
	require.Equal(t, int64(7), f.Publisher.PublishCreatedCalls()[0].UserID)

	f.Publisher.PublishCreatedFunc = func(context.Context, int64) error { return errors.New("redis is down") }
	require.NoError(t, f.Usecase.Record(context.Background(), event), "the notification is stored, so the event is done")
	require.Len(t, f.Publisher.PublishCreatedCalls(), 2)

	f.Notification.CreateFunc = func(context.Context, *gorm.DB, *entity.Notification) error { return errors.New("no database") }
	require.Error(t, f.Usecase.Record(context.Background(), event))
	require.Len(t, f.Publisher.PublishCreatedCalls(), 2)
}
