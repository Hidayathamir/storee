package logkit_test

import (
	"bytes"
	"context"
	"errors"
	"testing"

	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/logrushook"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/require"
)

func TestDecoratorLogAllowlist(t *testing.T) {
	defer logkit.SetLogger(logkit.Logger)
	var buf bytes.Buffer
	logger := logrus.New()
	logger.SetOutput(&buf)
	logger.SetLevel(logrus.DebugLevel)
	logger.SetFormatter(&logrus.JSONFormatter{})
	logger.AddHook(logrushook.NewLevelColorHook())
	logger.AddHook(logrushook.NewOtelHook())
	logkit.SetLogger(logger)
	fields := logrus.Fields{"id": int64(42), "count": "canary", "users": []string{"canary-hash"}, "res": "canary-url", "req": "canary-body"}
	logkit.LogMw(context.Background(), fields, nil)
	logkit.LogMw(context.Background(), fields, errors.New("canary-token"))
	logger.WithContext(context.Background()).WithError(errors.New("canary-error")).WithField("sql", "canary-query").Warn("database unavailable")
	logger.WithContext(context.Background()).WithFields(logrus.Fields{
		"event":  map[string]string{"token": "canary-token"},
		"fields": logrus.Fields{"id": int64(43), "body": "canary-chat", "count": "canary-signature"},
		"err":    errors.New("canary-password"),
	}).Warn("delivery failed")
	logger.WithContext(context.Background()).WithField("stack", "goroutine 1").WithField("panic_type", "string").Error("handler panicked")
	require.Contains(t, buf.String(), "goroutine 1", "a panic must keep its stack")
	require.Contains(t, buf.String(), "*errors.errorString", "a failure must keep its type")
	require.Contains(t, buf.String(), `"id":43`)
	require.Contains(t, buf.String(), "database unavailable")
	require.Contains(t, buf.String(), `"id":42`)
	require.NotContains(t, buf.String(), "canary")
}
