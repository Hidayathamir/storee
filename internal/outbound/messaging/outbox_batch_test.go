package messaging_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strconv"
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
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// countingProducer records every ProduceSync call so tests can prove the
// poller pipelines records into few variadic calls instead of one call per
// row. It can fail rows by idempotency-key id and can return results in
// reverse (completion) order, like real franz-go.
type countingProducer struct {
	failIDs     map[string]bool
	reverse     bool
	calls       int
	callSizes   []int
	produced    []*kgo.Record
	producedIDs []int64
	recContexts map[string]context.Context
}

func recordID(r *kgo.Record) int64 {
	for _, h := range r.Headers {
		if h.Key == "x-idempotency-key" {
			id, _ := strconv.ParseInt(string(h.Value), 10, 64)
			return id
		}
	}
	return 0
}

func (f *countingProducer) ProduceSync(_ context.Context, records ...*kgo.Record) kgo.ProduceResults {
	f.calls++
	f.callSizes = append(f.callSizes, len(records))
	if f.recContexts == nil {
		f.recContexts = map[string]context.Context{}
	}
	results := make(kgo.ProduceResults, 0, len(records))
	for _, r := range records {
		id := recordID(r)
		f.recContexts[strconv.FormatInt(id, 10)] = r.Context
		if f.failIDs[strconv.FormatInt(id, 10)] {
			results = append(results, kgo.ProduceResult{Record: r, Err: errors.New("unknown topic")})
			continue
		}
		f.produced = append(f.produced, r)
		f.producedIDs = append(f.producedIDs, id)
		results = append(results, kgo.ProduceResult{Record: r})
	}
	if f.reverse {
		for i, j := 0, len(results)-1; i < j; i, j = i+1, j-1 {
			results[i], results[j] = results[j], results[i]
		}
	}
	return results
}

type batchHarness struct {
	impl        *messaging.OutboxProducerImpl
	producer    *countingProducer
	markCalls   [][]int64
	producedIDs []int64
	failures    []failureCall
	findCalls   int
}

func (h *batchHarness) allMarked() []int64 { return h.producedIDs }

// newBatchHarness wires ProducePending against a counting producer and a
// repository that hands out one queued batch per FindPending call (empty
// once the queue is drained). cycles is the number of DB transactions the
// test expects ProducePending to open.
func newBatchHarness(t *testing.T, batches []entity.OutboxList, failIDs map[string]bool, reverse bool, cycles int) *batchHarness {
	t.Helper()

	h := &batchHarness{}
	h.producer = &countingProducer{failIDs: failIDs, reverse: reverse}

	cfg := config.NewConfig()

	sqlDB, mockDB, err := sqlmock.New()
	require.NoError(t, err)
	db, err := gorm.Open(postgres.New(postgres.Config{Conn: sqlDB, PreferSimpleProtocol: true}), &gorm.Config{})
	require.NoError(t, err)
	for range cycles {
		mockDB.ExpectBegin()
		mockDB.ExpectCommit()
	}
	t.Cleanup(func() { _ = mockDB.ExpectationsWereMet() })

	repo := &mock.OutboxRepositoryMock{
		FindPendingFunc: func(_ context.Context, _ *gorm.DB, outboxes *entity.OutboxList, _ int) error {
			var batch entity.OutboxList
			if h.findCalls < len(batches) {
				batch = batches[h.findCalls]
			}
			h.findCalls++
			*outboxes = batch
			return nil
		},
		MarkProducedFunc: func(_ context.Context, _ *gorm.DB, ids []int64) error {
			cp := append([]int64(nil), ids...)
			h.markCalls = append(h.markCalls, cp)
			h.producedIDs = append(h.producedIDs, ids...)
			return nil
		},
		RecordFailureFunc: func(_ context.Context, _ *gorm.DB, id int64, status string, attempts int, nextAttemptAt *time.Time, lastError string) error {
			h.failures = append(h.failures, failureCall{
				id:        id,
				attempts:  attempts,
				status:    status,
				inFuture:  nextAttemptAt != nil && nextAttemptAt.After(time.Now()),
				lastError: lastError,
			})
			return nil
		},
	}

	h.impl = &messaging.OutboxProducerImpl{
		Cfg:              cfg,
		DB:               db,
		Client:           h.producer,
		OutboxRepository: repo,
	}
	return h
}

func batchRow(id int64, key string) entity.Outbox {
	return entity.Outbox{ID: id, Topic: topic.EmailVerification.Primary, Key: key, Payload: []byte(`{}`), Status: entity.OutboxStatusPending}
}

// TestProducePending_EmptyKeyRowsBatchAndNeverBlock proves empty-key
// rows carry no ordering contract: they are all level 0, never blocked
// by a failed keyed row, and batch into the same call.
func TestProducePending_EmptyKeyRowsBatchAndNeverBlock(t *testing.T) {
	rows := entity.OutboxList{
		batchRow(1, "k"), batchRow(2, ""), batchRow(3, "k"), batchRow(4, ""),
	}
	h := newBatchHarness(t, []entity.OutboxList{rows}, map[string]bool{"1": true}, false, 1)

	require.NoError(t, h.impl.ProducePending(context.Background()))

	// The reason the level-0 rows are asserted as one call is because
	// level 0 = {1,2,4} goes out in one call, while row 3 (level 1, same
	// key as failed row 1) must never be sent.
	assert.Equal(t, 1, h.producer.calls)
	assert.Equal(t, []int{3}, h.producer.callSizes)
	assert.ElementsMatch(t, []int64{2, 4}, h.producer.producedIDs)
	assert.ElementsMatch(t, []int64{2, 4}, h.allMarked())
	require.Len(t, h.failures, 1)
	assert.Equal(t, int64(1), h.failures[0].id, "empty-key rows must never record failure for a keyed row's failure")
}

// TestProducePending_MidChainFailureBlocksLaterLevels proves a
// mid-chain failure blocks later levels: row 1 (level 0) succeeds,
// row 2 (level 1) fails, so row 3 (level 2) must never be sent in this
// cycle. The batch-specific risk is that the level-0 failure test
// cannot prove this.
func TestProducePending_MidChainFailureBlocksLaterLevels(t *testing.T) {
	rows := entity.OutboxList{
		batchRow(1, "k"), batchRow(2, "k"), batchRow(3, "k"), batchRow(4, "other"), batchRow(5, "other"),
	}
	h := newBatchHarness(t, []entity.OutboxList{rows}, map[string]bool{"2": true}, true, 1)

	require.NoError(t, h.impl.ProducePending(context.Background()))

	assert.Equal(t, 2, h.producer.calls, "level 0 {1,4}, level 1 {2,5}; level 2 {3} must be withheld")
	assert.Equal(t, []int{2, 2}, h.producer.callSizes)
	assert.ElementsMatch(t, []int64{1, 4, 5}, h.producer.producedIDs, "row 3 must never be sent ahead of failed row 2")
	assert.ElementsMatch(t, []int64{1, 4, 5}, h.allMarked())
	require.Len(t, h.failures, 1)
	assert.Equal(t, int64(2), h.failures[0].id)
	assert.Equal(t, 1, h.failures[0].attempts)
	assert.True(t, h.failures[0].inFuture)
}

// TestProducePending_BatchesDistinctKeysIntoOneCall proves distinct
// keys share one dependency level: a whole batch of them must go out
// in ONE variadic ProduceSync call, not one call (one broker wait) per
// row as the serial loop does today.
func TestProducePending_BatchesDistinctKeysIntoOneCall(t *testing.T) {
	rows := entity.OutboxList{}
	for i := int64(1); i <= 10; i++ {
		rows = append(rows, batchRow(i, strconv.FormatInt(i, 10)))
	}
	h := newBatchHarness(t, []entity.OutboxList{rows}, nil, false, 1)

	require.NoError(t, h.impl.ProducePending(context.Background()))

	assert.Equal(t, 1, h.producer.calls, "distinct keys must pipeline into one ProduceSync call")
	assert.Equal(t, []int{10}, h.producer.callSizes)
	require.Len(t, h.markCalls, 1)
	assert.ElementsMatch(t, []int64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}, h.allMarked())
	assert.Empty(t, h.failures)
}

// TestProducePending_LevelsPreserveSameKeyOrder proves rows of one
// (topic,key) form a chain: levels run sequentially, one variadic call
// per level, preserving per-key order.
func TestProducePending_LevelsPreserveSameKeyOrder(t *testing.T) {
	rows := entity.OutboxList{
		batchRow(1, "a"), batchRow(2, "b"), batchRow(3, "a"), batchRow(4, "b"), batchRow(5, "a"),
	}
	h := newBatchHarness(t, []entity.OutboxList{rows}, nil, false, 1)

	require.NoError(t, h.impl.ProducePending(context.Background()))

	assert.Equal(t, 3, h.producer.calls)
	assert.Equal(t, []int{2, 2, 1}, h.producer.callSizes)
	assert.Equal(t, []int64{1, 2, 3, 4, 5}, h.producer.producedIDs,
		"per-key order must be preserved: a-rows in id order 1,3,5")
	assert.ElementsMatch(t, []int64{1, 2, 3, 4, 5}, h.allMarked())
}

// TestProducePending_FailureBlocksLaterLevelsNotSameLevel proves a
// failed row blocks its same-key successors in LATER levels (never
// sent), while an unrelated key in the same level still flows. Results
// arrive in completion (reversed) order and must map back by record,
// not position.
func TestProducePending_FailureBlocksLaterLevelsNotSameLevel(t *testing.T) {
	rows := entity.OutboxList{
		batchRow(1, "k"), batchRow(2, "k"), batchRow(3, "k"), batchRow(4, "other"),
	}
	h := newBatchHarness(t, []entity.OutboxList{rows}, map[string]bool{"1": true}, true, 1)

	require.NoError(t, h.impl.ProducePending(context.Background()))

	assert.Equal(t, 1, h.producer.calls, "only level 0 may be sent: {1,4}")
	assert.Equal(t, []int{2}, h.producer.callSizes)
	assert.Equal(t, []int64{4}, h.producer.producedIDs, "rows 2 and 3 must never be sent ahead of failed row 1")
	assert.Equal(t, []int64{4}, h.allMarked())
	require.Len(t, h.failures, 1)
	assert.Equal(t, int64(1), h.failures[0].id)
	assert.Equal(t, 1, h.failures[0].attempts)
	assert.Equal(t, entity.OutboxStatusPending, h.failures[0].status)
	assert.True(t, h.failures[0].inFuture)
}

// TestProducePending_DrainsFullBatchesUntilPartial proves one
// ProducePending drains full batches within the tick instead of
// stopping after batch_size rows: a backlog larger than one batch
// empties in a single poll cycle.
func TestProducePending_DrainsFullBatchesUntilPartial(t *testing.T) {
	cfg := config.NewConfig()
	batchSize := cfg.GetOutboxBatchSize()
	require.Positive(t, batchSize)

	first := entity.OutboxList{}
	for i := int64(1); i <= int64(batchSize); i++ {
		first = append(first, batchRow(i, fmt.Sprintf("k%d", i)))
	}
	second := entity.OutboxList{batchRow(10001, "x"), batchRow(10002, "y"), batchRow(10003, "z")}
	h := newBatchHarness(t, []entity.OutboxList{first, second}, nil, false, 2)

	require.NoError(t, h.impl.ProducePending(context.Background()))

	assert.Equal(t, 2, h.findCalls, "full batch must trigger an immediate next fetch in the same tick")
	assert.Len(t, h.allMarked(), batchSize+3)
}

// statefulOutboxRepo replicates the real FindPending contract so the
// all-fail drain test can terminate on semantics: a row leaves the due
// set only when produced, backed off into the future, or dead, and
// successors of not-yet-due/dead predecessors are excluded. The reason
// the drain must still terminate when every row of a full batch fails
// is because the second fetch therefore returns empty on semantics,
// not on scripting.
type statefulOutboxRepo struct {
	rows     map[int64]*entity.Outbox
	produced map[int64]bool
}

func newStatefulRepo(rows entity.OutboxList) *statefulOutboxRepo {
	r := &statefulOutboxRepo{rows: map[int64]*entity.Outbox{}, produced: map[int64]bool{}}
	sorted := append(entity.OutboxList(nil), rows...)
	// The reason synthetic increasing times are used is because
	// created_at,id order then equals id order here.
	for i := range sorted {
		row := sorted[i]
		r.rows[row.ID] = &row
	}
	return r
}

func (r *statefulOutboxRepo) dueIDs(now time.Time) []int64 {
	var ids []int64
	for id, row := range r.rows {
		if row.Status != entity.OutboxStatusPending {
			continue
		}
		if row.NextAttemptAt != nil && row.NextAttemptAt.After(now) {
			continue
		}
		if row.Key != "" {
			blocked := false
			for _, other := range r.rows {
				if other.ID >= id || other.Topic != row.Topic || other.Key != row.Key {
					continue
				}
				if other.Status == entity.OutboxStatusDead {
					blocked = true
					break
				}
				if other.Status == entity.OutboxStatusPending &&
					(other.NextAttemptAt == nil || other.NextAttemptAt.After(now)) {
					blocked = true
					break
				}
			}
			if blocked {
				continue
			}
		}
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	return ids
}

func (r *statefulOutboxRepo) findPending(_ context.Context, _ *gorm.DB, outboxes *entity.OutboxList, limit int) error {
	due := r.dueIDs(time.Now())
	if len(due) > limit {
		due = due[:limit]
	}
	*outboxes = nil
	for _, id := range due {
		*outboxes = append(*outboxes, *r.rows[id])
	}
	return nil
}

func (r *statefulOutboxRepo) markProduced(_ context.Context, _ *gorm.DB, ids []int64) error {
	for _, id := range ids {
		r.produced[id] = true
		r.rows[id].Status = entity.OutboxStatusProduced
	}
	return nil
}

func (r *statefulOutboxRepo) recordFailure(_ context.Context, _ *gorm.DB, id int64, status string, attempts int, nextAttemptAt *time.Time, _ string) error {
	row := r.rows[id]
	row.Status = status
	row.AttemptCount = attempts
	row.NextAttemptAt = nextAttemptAt
	return nil
}

func TestProducePending_DrainTerminatesWhenBatchAllFails(t *testing.T) {
	cfg := config.NewConfig()
	batchSize := cfg.GetOutboxBatchSize()
	require.Positive(t, batchSize)

	first := entity.OutboxList{}
	failIDs := map[string]bool{}
	for i := int64(1); i <= int64(batchSize); i++ {
		first = append(first, batchRow(i, fmt.Sprintf("k%d", i)))
		failIDs[strconv.FormatInt(i, 10)] = true
	}
	repo := newStatefulRepo(first)

	sqlDB, mockDB, err := sqlmock.New()
	require.NoError(t, err)
	db, err := gorm.Open(postgres.New(postgres.Config{Conn: sqlDB, PreferSimpleProtocol: true}), &gorm.Config{})
	require.NoError(t, err)
	mockDB.ExpectBegin()
	mockDB.ExpectCommit()
	mockDB.ExpectBegin()
	mockDB.ExpectCommit()
	t.Cleanup(func() { _ = mockDB.ExpectationsWereMet() })

	impl := &messaging.OutboxProducerImpl{
		Cfg:    cfg,
		DB:     db,
		Client: &countingProducer{failIDs: failIDs},
		OutboxRepository: &mock.OutboxRepositoryMock{
			FindPendingFunc:   repo.findPending,
			MarkProducedFunc:  repo.markProduced,
			RecordFailureFunc: repo.recordFailure,
		},
	}

	require.NoError(t, impl.ProducePending(context.Background()))

	// The reason termination is asserted here is because reaching here at
	// all proves termination; the semantics that caused it are that every
	// row backed off into the future and none was produced.
	due := repo.dueIDs(time.Now())
	assert.Empty(t, due, "all failed rows must have left the due set via backoff")
	assert.Empty(t, repo.produced)
	for id, row := range repo.rows {
		assert.Equal(t, entity.OutboxStatusPending, row.Status)
		assert.Equal(t, 1, row.AttemptCount, "row %d", id)
		require.NotNil(t, row.NextAttemptAt)
		assert.True(t, row.NextAttemptAt.After(time.Now()), "row %d must be backed off", id)
	}
}

// TestProducePending_PerRecordTraceContextInBatch proves batching does
// not lose per-row trace parents: each record in the single variadic
// call carries its own row's extracted context (record.Context), which
// franz-go keeps and kotel reads per record.
func TestProducePending_PerRecordTraceContextInBatch(t *testing.T) {
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(propagation.TraceContext{}, propagation.Baggage{}))

	wantTraceIDs := map[int64]string{
		1: "11111111111111111111111111111111",
		2: "22222222222222222222222222222222",
		3: "33333333333333333333333333333333",
	}
	rows := entity.OutboxList{}
	for id, traceID := range wantTraceIDs {
		carrier, _ := json.Marshal(map[string]string{
			"traceparent": fmt.Sprintf("00-%s-aaaaaaaaaaaaaaaa-01", traceID),
		})
		row := batchRow(id, strconv.FormatInt(id, 10))
		row.TraceContext = string(carrier)
		rows = append(rows, row)
	}
	h := newBatchHarness(t, []entity.OutboxList{rows}, nil, false, 1)

	require.NoError(t, h.impl.ProducePending(context.Background()))

	assert.Equal(t, 1, h.producer.calls)
	for id, want := range wantTraceIDs {
		recCtx := h.producer.recContexts[strconv.FormatInt(id, 10)]
		require.NotNil(t, recCtx, "record %d must carry its row trace context", id)
		sc := trace.SpanContextFromContext(recCtx)
		assert.True(t, sc.IsValid(), "record %d context must carry a valid span context", id)
		assert.Equal(t, want, sc.TraceID().String())
	}
}
