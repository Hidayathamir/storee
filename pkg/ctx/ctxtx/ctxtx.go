package ctxtx

import (
	"context"

	"gorm.io/gorm"
)

type txContextKey struct{}

var txKey = txContextKey{}

// holder carries the transaction and its after-commit hooks through ctx.
type holder struct {
	tx    *gorm.DB
	hooks []func()
}

// get returns the holder stored in ctx, or nil when ctx carries none.
func get(ctx context.Context) *holder {
	if val, ok := ctx.Value(txKey).(*holder); ok {
		return val
	}
	return nil
}

// WithTx returns a context carrying tx and an empty after-commit hook list.
func WithTx(ctx context.Context, tx *gorm.DB) context.Context {
	return context.WithValue(ctx, txKey, &holder{tx: tx})
}

// DB returns the transaction carried by ctx, or fallback when ctx has none.
func DB(ctx context.Context, fallback *gorm.DB) *gorm.DB {
	if h := get(ctx); h != nil && h.tx != nil {
		return h.tx
	}
	return fallback
}

// HasTx reports whether ctx carries a transaction.
func HasTx(ctx context.Context) bool {
	h := get(ctx)
	return h != nil && h.tx != nil
}

// AfterCommit registers fn to run after the transaction in ctx commits.
// When ctx carries no holder, fn runs immediately.
func AfterCommit(ctx context.Context, fn func()) {
	if fn == nil {
		return
	}
	if h := get(ctx); h != nil {
		h.hooks = append(h.hooks, fn)
		return
	}
	fn()
}

// RunAfterCommitHooks drains the hooks registered in ctx in registration
// order, swallowing panics. The hook list is cleared before any hook runs.
func RunAfterCommitHooks(ctx context.Context) {
	h := get(ctx)
	if h == nil {
		return
	}
	hooks := h.hooks
	h.hooks = nil
	for _, fn := range hooks {
		runHook(fn)
	}
}

// HookCount returns how many after-commit hooks ctx currently holds.
func HookCount(ctx context.Context) int {
	if h := get(ctx); h != nil {
		return len(h.hooks)
	}
	return 0
}

// TruncateHooks drops hooks beyond n, for rolling back to a savepoint
// snapshot. It does nothing when ctx carries no holder.
func TruncateHooks(ctx context.Context, n int) {
	h := get(ctx)
	if h == nil {
		return
	}
	if n < 0 {
		n = 0
	}
	if n < len(h.hooks) {
		h.hooks = h.hooks[:n]
	}
}

// runHook runs fn, swallowing any panic it raises.
func runHook(fn func()) {
	defer func() {
		_ = recover()
	}()
	fn()
}
