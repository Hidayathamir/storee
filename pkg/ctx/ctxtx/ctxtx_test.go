package ctxtx_test

import (
	"context"
	"testing"

	"github.com/Hidayathamir/storee/pkg/ctx/ctxtx"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestNoHolderDefaults(t *testing.T) {
	ctx := context.Background()
	fallback := &gorm.DB{}

	assert.False(t, ctxtx.HasTx(ctx))
	assert.Same(t, fallback, ctxtx.DB(ctx, fallback))
	assert.Equal(t, 0, ctxtx.HookCount(ctx))

	ctxtx.TruncateHooks(ctx, 0)
	ctxtx.RunAfterCommitHooks(ctx)
}

func TestDBAndHasTxWithHolder(t *testing.T) {
	ctx := context.Background()
	fallback := &gorm.DB{}

	assert.False(t, ctxtx.HasTx(ctxtx.WithTx(ctx, nil)))
	assert.Same(t, fallback, ctxtx.DB(ctxtx.WithTx(ctx, nil), fallback))

	tx := &gorm.DB{}
	txCtx := ctxtx.WithTx(ctx, tx)
	assert.True(t, ctxtx.HasTx(txCtx))
	assert.Same(t, tx, ctxtx.DB(txCtx, fallback))
}

func TestDBResolvesCtxTxOverFallback(t *testing.T) {
	fallback := &gorm.DB{}
	tx := &gorm.DB{}

	assert.Same(t, fallback, ctxtx.DB(context.Background(), fallback))
	assert.False(t, ctxtx.HasTx(context.Background()))

	ctx := ctxtx.WithTx(context.Background(), tx)
	assert.True(t, ctxtx.HasTx(ctx))
	assert.Same(t, tx, ctxtx.DB(ctx, fallback))
}

func TestAfterCommitNoHolderRunsImmediately(t *testing.T) {
	ran := false
	ctxtx.AfterCommit(context.Background(), func() { ran = true })
	assert.True(t, ran)

	ctxtx.AfterCommit(context.Background(), nil)
}

func TestAfterCommitWithHolderDefersUntilRun(t *testing.T) {
	txCtx := ctxtx.WithTx(context.Background(), &gorm.DB{})
	var order []int
	for _, n := range []int{1, 2, 3} {
		ntx := n
		ctxtx.AfterCommit(txCtx, func() { order = append(order, ntx) })
	}

	assert.Equal(t, 3, ctxtx.HookCount(txCtx))
	assert.Empty(t, order)

	ctxtx.RunAfterCommitHooks(txCtx)
	assert.Equal(t, []int{1, 2, 3}, order)
	assert.Equal(t, 0, ctxtx.HookCount(txCtx))
}

func TestRunAfterCommitHooksSwallowsPanicAndClearsFirst(t *testing.T) {
	txCtx := ctxtx.WithTx(context.Background(), &gorm.DB{})
	var order []string
	ctxtx.AfterCommit(txCtx, func() { order = append(order, "first") })
	ctxtx.AfterCommit(txCtx, func() { panic("hook boom") })
	ctxtx.AfterCommit(txCtx, func() {
		order = append(order, "third")
		require.Equal(t, 0, ctxtx.HookCount(txCtx))
	})

	require.NotPanics(t, func() { ctxtx.RunAfterCommitHooks(txCtx) })
	assert.Equal(t, []string{"first", "third"}, order)
	assert.Equal(t, 0, ctxtx.HookCount(txCtx))
}

func TestTruncateHooks(t *testing.T) {
	txCtx := ctxtx.WithTx(context.Background(), &gorm.DB{})
	var order []int
	for _, n := range []int{1, 2, 3} {
		ntx := n
		ctxtx.AfterCommit(txCtx, func() { order = append(order, ntx) })
	}

	ctxtx.TruncateHooks(txCtx, 2)
	assert.Equal(t, 2, ctxtx.HookCount(txCtx))

	ctxtx.TruncateHooks(txCtx, 99)
	assert.Equal(t, 2, ctxtx.HookCount(txCtx))

	ctxtx.TruncateHooks(txCtx, -1)
	assert.Equal(t, 0, ctxtx.HookCount(txCtx))

	ctxtx.RunAfterCommitHooks(txCtx)
	assert.Empty(t, order)
}
