package repository_test

import (
	"context"
	"errors"
	"strconv"
	"testing"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/internal/outbound/messaging"
	"github.com/Hidayathamir/storee/internal/outbound/repository"
	"github.com/Hidayathamir/storee/internal/testkit"
	"github.com/stretchr/testify/require"
	"github.com/twmb/franz-go/pkg/kgo"
)

type orderedSink struct {
	attempts []string
	failAt   string
}

func (s *orderedSink) ProduceSync(_ context.Context, records ...*kgo.Record) kgo.ProduceResults {
	results := make(kgo.ProduceResults, 0, len(records))
	for _, record := range records {
		value := string(record.Value)
		s.attempts = append(s.attempts, value)
		result := kgo.ProduceResult{Record: record}
		if value == s.failAt {
			result.Err = errors.New("simulated publish failure")
		}
		results = append(results, result)
	}
	return results
}

func TestOutboxOrderPostgres(t *testing.T) {
	cfg, db := testkit.DisposableSchema(t)
	cfg.Set(config.OutboxBatchSize, 20)
	require.NoError(t, db.Exec("CREATE TABLE outboxes (LIKE public.outboxes INCLUDING DEFAULTS)").Error)
	require.NoError(t, db.Exec(`INSERT INTO outboxes (id, topic, key, payload, created_at)
		SELECT n, 'probe', 'same', convert_to(n::text, 'UTF8'), now() - n * interval '1 millisecond'
		FROM generate_series(1,100) n`).Error)
	ctx := context.Background()
	repo := repository.NewOutboxRepository(cfg)
	sink := &orderedSink{}
	relay := &messaging.OutboxProducerImpl{Cfg: cfg, DB: db, Client: sink, OutboxRepository: repo}
	require.NoError(t, relay.ProducePending(ctx))
	require.Len(t, sink.attempts, 100)
	for i, value := range sink.attempts {
		require.Equal(t, strconv.Itoa(i+1), value)
	}

	require.NoError(t, db.Exec(`INSERT INTO outboxes (id, topic, key, payload)
		SELECT n, 'probe', 'same', convert_to(n::text, 'UTF8') FROM generate_series(101,103) n`).Error)
	sink.failAt = "102"
	require.NoError(t, relay.ProducePending(ctx))
	require.Equal(t, []string{"101", "102"}, sink.attempts[100:])
	for _, tc := range []struct {
		state string
		due   int
	}{
		{"next_attempt_at=now()+interval '1 hour'", 0},
		{"next_attempt_at=now()-interval '1 hour'", 2},
		{"next_attempt_at=NULL", 2},
		{"status='dead'", 0},
	} {
		require.NoError(t, db.Exec("UPDATE outboxes SET "+tc.state+" WHERE id=102").Error)
		var pending entity.OutboxList
		require.NoError(t, repo.FindPending(ctx, db, &pending, 20))
		require.Len(t, pending, tc.due, tc.state)
	}
}
