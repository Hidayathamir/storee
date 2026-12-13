package messaging_test

import (
	"testing"

	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/internal/outbound/messaging"
	"github.com/Hidayathamir/storee/pkg/constant/topic"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBuildOutboxRecord_CarriesEntityKey(t *testing.T) {
	record := messaging.BuildOutboxRecord(entity.Outbox{
		ID:      42,
		Topic:   topic.EmailVerification.Primary,
		Key:     "7",
		Payload: []byte(`{"user_id":7}`),
	})

	require.NotNil(t, record)
	assert.Equal(t, topic.EmailVerification.Primary, record.Topic)
	// The reason the Kafka record key is asserted is because the key pins
	// an entity to one partition; without it, same-entity events scatter
	// and can arrive out of order.
	assert.Equal(t, []byte("7"), record.Key)
	assert.Equal(t, []byte(`{"user_id":7}`), record.Value)
	require.Len(t, record.Headers, 1)
	assert.Equal(t, "x-idempotency-key", record.Headers[0].Key)
	assert.Equal(t, []byte("42"), record.Headers[0].Value)
}

func TestBuildOutboxRecord_EmptyKeyStaysUnset(t *testing.T) {
	// The reason rows inserted before the key was populated keep today's
	// behavior is because they carry no key, so franz-go assigns the
	// partition.
	record := messaging.BuildOutboxRecord(entity.Outbox{
		ID:      1,
		Topic:   topic.EmailVerification.Primary,
		Payload: []byte(`{}`),
	})

	require.NotNil(t, record)
	assert.Empty(t, record.Key)
}
