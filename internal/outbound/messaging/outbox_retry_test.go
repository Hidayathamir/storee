package messaging_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/internal/mock"
	"github.com/Hidayathamir/storee/internal/outbound/messaging"
	"github.com/Hidayathamir/storee/pkg/constant/topic"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/twmb/franz-go/pkg/kgo"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// fakeSyncProducer scripts ProduceSync outcomes per topic and per
// idempotency-key (the outbox row id). A record matching either always
// errors; every other record succeeds.
type fakeSyncProducer struct {
	failTopics map[string]bool
	failIDs    map[string]bool
	produced   []*kgo.Record
}

func (f *fakeSyncProducer) ProduceSync(_ context.Context, records ...*kgo.Record) kgo.ProduceResults {
	results := make(kgo.ProduceResults, 0, len(records))
	for _, r := range records {
		id := ""
		for _, h := range r.Headers {
			if h.Key == "x-idempotency-key" {
				id = string(h.Value)
			}
		}
		if f.failTopics[r.Topic] || f.failIDs[id] {
			results = append(results, kgo.ProduceResult{Record: r, Err: errors.New("unknown topic")})
			continue
		}
		f.produced = append(f.produced, r)
		results = append(results, kgo.ProduceResult{Record: r})
	}
	return results
}

type failureCall struct {
	id        int64
	attempts  int
	status    string
	inFuture  bool
	lastError string
}

// newOutboxProducerWithFake wires ProducePending against a fake producer and a
// fake repository that returns the given rows once, then records every
// MarkProduced and RecordFailure call. It returns the producer impl and a
// pointer to the recorded failure calls.
func newOutboxProducerWithFake(
	t *testing.T,
	rows entity.OutboxList,
	failTopics map[string]bool,
	failures *[]failureCall,
) *messaging.OutboxProducerImpl {
	t.Helper()

	cfg := config.NewConfig()

	sqlDB, mockDB, err := sqlmock.New()
	require.NoError(t, err)
	db, err := gorm.Open(postgres.New(postgres.Config{Conn: sqlDB, PreferSimpleProtocol: true}), &gorm.Config{})
	require.NoError(t, err)
	mockDB.ExpectBegin()
	mockDB.ExpectCommit()
	t.Cleanup(func() { _ = mockDB.ExpectationsWereMet() })

	repo := &mock.OutboxRepositoryMock{
		FindPendingFunc: func(_ context.Context, _ *gorm.DB, outboxes *entity.OutboxList, _ int) error {
			*outboxes = rows
			return nil
		},
		MarkProducedFunc: func(_ context.Context, _ *gorm.DB, _ []int64) error {
			return nil
		},
		RecordFailureFunc: func(_ context.Context, _ *gorm.DB, id int64, status string, attempts int, nextAttemptAt *time.Time, lastError string) error {
			*failures = append(*failures, failureCall{
				id:        id,
				attempts:  attempts,
				status:    status,
				inFuture:  nextAttemptAt != nil && nextAttemptAt.After(time.Now()),
				lastError: lastError,
			})
			return nil
		},
	}

	return &messaging.OutboxProducerImpl{
		Cfg:              cfg,
		DB:               db,
		Client:           &fakeSyncProducer{failTopics: failTopics},
		OutboxRepository: repo,
	}
}

// TestProducePending_PoisonRowDoesNotStarveHealthyRow proves a
// permanently failing row does not hold its batch hostage: the healthy
// row behind it is still produced in the same cycle, and the poison
// row records a retry (attempts incremented, still pending, next
// attempt in the future).
func TestProducePending_PoisonRowDoesNotStarveHealthyRow(t *testing.T) {
	failures := []failureCall{}
	rows := entity.OutboxList{
		{ID: 1, Topic: "bad.topic", Key: "7", Payload: []byte(`{}`), Status: entity.OutboxStatusPending},
		{ID: 2, Topic: topic.OrderStatus.Primary, Key: "7", Payload: []byte(`{}`), Status: entity.OutboxStatusPending},
	}
	impl := newOutboxProducerWithFake(t, rows, map[string]bool{"bad.topic": true}, &failures)

	// The reason no DB transaction wraps this test is because it runs the
	// same cycle the worker runs.
	err := impl.ProducePending(context.Background())
	require.NoError(t, err)

	fake := impl.Client.(*fakeSyncProducer)
	require.Len(t, fake.produced, 1, "healthy row behind a poison row must be produced in the same cycle")

	require.Len(t, failures, 1)
	assert.Equal(t, int64(1), failures[0].id)
	assert.Equal(t, 1, failures[0].attempts)
	assert.Equal(t, entity.OutboxStatusPending, failures[0].status)
	assert.True(t, failures[0].inFuture, "failed row must back off, not retry immediately next poll")
	assert.NotEmpty(t, failures[0].lastError)
}

// TestProducePending_RowGoesDeadAtMaxAttempts proves a row that has
// already failed maxAttempts-1 times goes dead on the next failure:
// terminal, never re-fetched as pending again (status=dead).
func TestProducePending_RowGoesDeadAtMaxAttempts(t *testing.T) {
	cfg := config.NewConfig()
	maxAttempts := cfg.GetOutboxMaxAttempts()
	require.Positive(t, maxAttempts)

	failures := []failureCall{}
	rows := entity.OutboxList{
		{ID: 1, Topic: "bad.topic", Key: "7", Payload: []byte(`{}`), Status: entity.OutboxStatusPending, AttemptCount: maxAttempts - 1},
	}
	impl := newOutboxProducerWithFake(t, rows, map[string]bool{"bad.topic": true}, &failures)

	err := impl.ProducePending(context.Background())
	require.NoError(t, err)

	require.Len(t, failures, 1)
	assert.Equal(t, int64(1), failures[0].id)
	assert.Equal(t, maxAttempts, failures[0].attempts)
	assert.Equal(t, entity.OutboxStatusDead, failures[0].status, "row at max attempts must go dead, not stay pending")
}

// TestProducePending_SameKeySkipsLaterRowAfterFailure proves same-key
// ordering: when the earlier row of a (topic, key) fails in this batch,
// the later same-(topic, key) row must not be produced ahead of it in
// the same cycle. A different key in the same batch still flows.
func TestProducePending_SameKeySkipsLaterRowAfterFailure(t *testing.T) {
	failures := []failureCall{}
	rows := entity.OutboxList{
		{ID: 1, Topic: topic.OrderStatus.Primary, Key: "7", Payload: []byte(`{}`), Status: entity.OutboxStatusPending},
		{ID: 2, Topic: topic.OrderStatus.Primary, Key: "7", Payload: []byte(`{}`), Status: entity.OutboxStatusPending},
		{ID: 3, Topic: topic.OrderStatus.Primary, Key: "9", Payload: []byte(`{}`), Status: entity.OutboxStatusPending},
	}
	impl := newOutboxProducerWithFake(t, rows, nil, &failures)
	impl.Client.(*fakeSyncProducer).failIDs = map[string]bool{"1": true}

	err := impl.ProducePending(context.Background())
	require.NoError(t, err)

	fake := impl.Client.(*fakeSyncProducer)
	require.Len(t, fake.produced, 1, "only the other-key row may be produced; the same-key successor must wait")
	assert.Equal(t, []byte("9"), fake.produced[0].Key)
}

func TestRetryPlan_BackoffAndDeadThreshold(t *testing.T) {
	cfg := config.NewConfig()
	base := cfg.GetOutboxRetryBaseSeconds()
	capSecs := cfg.GetOutboxRetryMaxSeconds()
	maxAttempts := cfg.GetOutboxMaxAttempts()
	require.Positive(t, base)
	require.Positive(t, capSecs)
	require.Positive(t, maxAttempts)

	now := time.Unix(1_700_000_000, 0)

	testCases := []struct {
		name      string
		attempts  int
		wantDelay time.Duration
		wantDead  bool
	}{
		{name: "first failure backs off by base", attempts: 1, wantDelay: time.Duration(base) * time.Second},
		{name: "second failure doubles", attempts: 2, wantDelay: time.Duration(base*2) * time.Second},
		{name: "delay is capped at max", attempts: maxAttempts - 1, wantDelay: time.Duration(capSecs) * time.Second},
		{name: "reaching max attempts is dead", attempts: maxAttempts, wantDead: true},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			next, dead := messaging.RetryPlan(tc.attempts, now, cfg)

			assert.Equal(t, tc.wantDead, dead)
			if tc.wantDead {
				return
			}
			assert.Equal(t, now.Add(tc.wantDelay), next)
		})
	}
}
