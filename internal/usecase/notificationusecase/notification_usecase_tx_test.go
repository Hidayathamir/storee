package notificationusecase_test

import (
	"context"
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
