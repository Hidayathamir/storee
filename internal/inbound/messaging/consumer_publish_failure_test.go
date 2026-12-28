package messaging_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/Hidayathamir/storee/internal/inbound/messaging"
	"github.com/Hidayathamir/storee/internal/mock"
	"github.com/Hidayathamir/storee/pkg/constant/consumergroup"
	"github.com/Hidayathamir/storee/pkg/constant/topic"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/twmb/franz-go/pkg/kgo"
)

// fakeProducer fails every publish when err is set. It records every record
// handed to ProduceSync so tests can assert which topic was targeted.
type fakeProducer struct {
	mu      sync.Mutex
	err     error
	records []*kgo.Record
}

func (p *fakeProducer) ProduceSync(_ context.Context, rs ...*kgo.Record) kgo.ProduceResults {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.records = append(p.records, rs...)
	results := make(kgo.ProduceResults, 0, len(rs))
	for _, r := range rs {
		// The reason this fake mutates Offset is because real franz-go rewrites
		// Offset on ProduceSync; the mutation proves the loop snapshots before
		// publish, not after.
		r.Offset = -999
		results = append(results, kgo.ProduceResult{Record: r, Err: p.err})
	}
	return results
}

func (p *fakeProducer) count() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return len(p.records)
}

func (p *fakeProducer) topics() []string {
	p.mu.Lock()
	defer p.mu.Unlock()
	out := make([]string, 0, len(p.records))
	for _, r := range p.records {
		out = append(out, r.Topic)
	}
	return out
}

// fakeConsumerClient replays scripted fetches, then blocks until ctx is done
// and returns an empty fetch. It records commits and SetOffsets calls.
type fakeConsumerClient struct {
	mu         sync.Mutex
	script     []kgo.Fetches
	commits    int
	setOffsets []map[string]map[int32]kgo.EpochOffset
	closed     bool
}

func (c *fakeConsumerClient) PollRecords(ctx context.Context, _ int) kgo.Fetches {
	c.mu.Lock()
	if len(c.script) > 0 {
		f := c.script[0]
		c.script = c.script[1:]
		c.mu.Unlock()
		return f
	}
	c.mu.Unlock()
	<-ctx.Done()
	return kgo.Fetches{}
}

func (c *fakeConsumerClient) CommitUncommittedOffsets(ctx context.Context) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.commits++
	return nil
}

func (c *fakeConsumerClient) SetOffsets(setOffsets map[string]map[int32]kgo.EpochOffset) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.setOffsets = append(c.setOffsets, setOffsets)
}

func (c *fakeConsumerClient) Close() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.closed = true
}

func (c *fakeConsumerClient) commitCount() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.commits
}

func (c *fakeConsumerClient) setOffsetCalls() []map[string]map[int32]kgo.EpochOffset {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make([]map[string]map[int32]kgo.EpochOffset, len(c.setOffsets))
	copy(out, c.setOffsets)
	return out
}

func makeRecord(topicName string, partition int32, offset int64, headers ...kgo.RecordHeader) *kgo.Record {
	return &kgo.Record{
		Key:         []byte("key"),
		Value:       []byte("value"),
		Topic:       topicName,
		Partition:   partition,
		Offset:      offset,
		LeaderEpoch: 3,
		Headers:     headers,
	}
}

func fetchesFor(records ...*kgo.Record) kgo.Fetches {
	return kgo.Fetches{{Topics: []kgo.FetchTopic{{
		Topic:      records[0].Topic,
		Partitions: []kgo.FetchPartition{{Partition: records[0].Partition, Records: records}},
	}}}}
}

// runConsumer starts the loop, waits until cond holds, then cancels so the
// loop exits via its ctx check. Assertions run after the loop has stopped.
func runConsumer(t *testing.T, consume func(ctx context.Context), cond func() bool) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		consume(ctx)
	}()
	waitFor(t, "consumer loop did not reach the expected state", cond)
	cancel()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		require.Fail(t, "consumer did not stop after context cancellation")
	}
}

func waitFor(t *testing.T, msg string, cond func() bool) {
	t.Helper()
	require.Eventually(t, cond, 5*time.Second, 10*time.Millisecond, msg)
}

var (
	errHandler = errors.New("handler failed")
	errPublish = errors.New("produce failed")
)

func TestConsumeEventSingle_RetryPublishFailure_DoesNotCommitAndRewinds(t *testing.T) {
	producer := &fakeProducer{err: errPublish}
	record := makeRecord(topic.OrderStatus.Primary, 1, 42)
	client := &fakeConsumerClient{script: []kgo.Fetches{fetchesFor(record)}}

	runConsumer(t, func(ctx context.Context) {
		messaging.ConsumeEventSingleWithClient(ctx, producer, client, "g1", topic.OrderStatus, func(_ context.Context, _ *kgo.Record) error {
			return errHandler
		})
	}, func() bool { return producer.count() >= 1 })
	assert.Equal(t, []string{topic.OrderStatus.Retry()}, producer.topics())
	assert.Zero(t, client.commitCount(), "offset must not commit when the retry publish fails")
	calls := client.setOffsetCalls()
	require.Len(t, calls, 1, "failed record must be rewound so the next poll redelivers it")
	assert.Equal(t, kgo.EpochOffset{Epoch: 3, Offset: 42}, calls[0][topic.OrderStatus.Primary][1])
}

func TestConsumeEventSingle_RetryPublishSuccess_Commits(t *testing.T) {
	producer := &fakeProducer{}
	record := makeRecord(topic.OrderStatus.Primary, 1, 42)
	client := &fakeConsumerClient{script: []kgo.Fetches{fetchesFor(record)}}

	runConsumer(t, func(ctx context.Context) {
		messaging.ConsumeEventSingleWithClient(ctx, producer, client, "g1", topic.OrderStatus, func(_ context.Context, _ *kgo.Record) error {
			return errHandler
		})
	}, func() bool { return client.commitCount() >= 1 })
	assert.Equal(t, []string{topic.OrderStatus.Retry()}, producer.topics())
	assert.Empty(t, client.setOffsetCalls())
}

func TestConsumeEventSingle_DLQPublishFailure_DoesNotCommitAndRewinds(t *testing.T) {
	producer := &fakeProducer{err: errPublish}
	record := makeRecord(topic.OrderStatus.Primary, 2, 7)
	client := &fakeConsumerClient{script: []kgo.Fetches{fetchesFor(record)}}

	runConsumer(t, func(ctx context.Context) {
		messaging.ConsumeEventSingleWithClient(ctx, producer, client, "g1", topic.OrderStatus, func(_ context.Context, _ *kgo.Record) error {
			return errkit.WrapNonRetryable(errHandler)
		})
	}, func() bool { return producer.count() >= 1 })
	assert.Equal(t, []string{topic.OrderStatus.DLQ()}, producer.topics())
	assert.Zero(t, client.commitCount(), "offset must not commit when the DLQ publish fails")
	calls := client.setOffsetCalls()
	require.Len(t, calls, 1)
	assert.Equal(t, kgo.EpochOffset{Epoch: 3, Offset: 7}, calls[0][topic.OrderStatus.Primary][2])
}

func TestMixedPollProcessesHealthyPartitionBeforeNextOffset(t *testing.T) {
	for _, mode := range []string{"single", "batch"} {
		t.Run(mode, func(t *testing.T) {
			first := fetchesFor(makeRecord(topic.OrderStatus.Primary, 0, 41))
			first[0].Topics[0].Partitions = append(first[0].Topics[0].Partitions, kgo.FetchPartition{Partition: 1, Err: errHandler})
			second := fetchesFor(makeRecord(topic.OrderStatus.Primary, 0, 42))
			client := &fakeConsumerClient{script: []kgo.Fetches{first, second}}
			producer := &fakeProducer{}
			var handled []int64
			var priorCommits []int
			process := func(_ context.Context, record *kgo.Record) error {
				handled = append(handled, record.Offset)
				priorCommits = append(priorCommits, client.commitCount())
				return nil
			}
			runConsumer(t, func(ctx context.Context) {
				if mode == "single" {
					messaging.ConsumeEventSingleWithClient(ctx, producer, client, "likes", topic.OrderStatus, process)
					return
				}
				messaging.ConsumeEventBatchWithClient(ctx, producer, client, "likes", topic.OrderStatus, func(ctx context.Context, records []*kgo.Record) error {
					for _, record := range records {
						_ = process(ctx, record)
					}
					return nil
				})
			}, func() bool { return client.commitCount() == 2 })
			require.Equal(t, []int64{41, 42}, handled)
			require.Equal(t, []int{0, 1}, priorCommits)
			require.Zero(t, producer.count())
		})
	}
}

func TestBatchFailureDestination(t *testing.T) {
	for _, tc := range []struct {
		name string
		dest string
		fail func() error
	}{
		{"panic", topic.OrderStatus.DLQ(), func() error { panic("handler failed") }},
		{"permanent", topic.OrderStatus.DLQ(), func() error { return errkit.Wrap(errkit.WrapNonRetryable(errHandler), "handler") }},
		{"transient", topic.OrderStatus.Retry(), func() error { return errHandler }},
	} {
		for _, publish := range []struct {
			name string
			err  error
		}{{"success", nil}, {"failure", errPublish}} {
			t.Run(tc.name+"/"+publish.name, func(t *testing.T) {
				producer := &fakeProducer{err: publish.err}
				record := makeRecord(topic.OrderStatus.Primary, 0, 10)
				client := &fakeConsumerClient{script: []kgo.Fetches{fetchesFor(record)}}
				runConsumer(t, func(ctx context.Context) {
					messaging.ConsumeEventBatchWithClient(ctx, producer, client, "likes", topic.OrderStatus, func(context.Context, []*kgo.Record) error {
						return tc.fail()
					})
				}, func() bool { return client.commitCount() > 0 || len(client.setOffsetCalls()) > 0 })
				require.Equal(t, []string{tc.dest}, producer.topics())
				if publish.err == nil {
					require.Equal(t, 1, client.commitCount())
					require.Empty(t, client.setOffsetCalls())
					return
				}
				require.Zero(t, client.commitCount())
				offsets := client.setOffsetCalls()
				require.Len(t, offsets, 1)
				require.Equal(t, int64(10), offsets[0][topic.OrderStatus.Primary][0].Offset)
			})
		}
	}
}

func TestRetryOnlyReachesOriginalGroup(t *testing.T) {
	for _, target := range []string{"notify", "count"} {
		t.Run(target, func(t *testing.T) {
			record := recordWithKey("unique")
			source := &fakeConsumerClient{script: []kgo.Fetches{fetchesFor(record)}}
			producer := &fakeProducer{}
			runConsumer(t, func(ctx context.Context) {
				messaging.ConsumeEventSingleWithClient(ctx, producer, source, target, topic.OrderStatus, func(context.Context, *kgo.Record) error {
					return errHandler
				})
			}, func() bool { return source.commitCount() == 1 })
			require.Equal(t, []string{topic.OrderStatus.Retry()}, producer.topics())

			var delivered []string
			for _, group := range []string{"notify", "count"} {
				retry := &fakeConsumerClient{script: []kgo.Fetches{fetchesFor(producer.records[0])}}
				runConsumer(t, func(ctx context.Context) {
					messaging.ConsumeEventRetryWithClient(ctx, producer, retry, group+".retry", topic.OrderStatus, func(_ context.Context, r *kgo.Record) error {
						delivered = append(delivered, group)
						return nil
					}, 3)
				}, func() bool { return retry.commitCount() == 1 })
			}
			require.Equal(t, []string{target}, delivered)
			require.Equal(t, 1, producer.count())
			require.Contains(t, producer.records[0].Headers, kgo.RecordHeader{Key: "x-idempotency-key", Value: []byte("unique")})
		})
	}
}

func TestConsumeEventRetry_ExhaustedDLQPublishFailure_DoesNotCommitAndRewinds(t *testing.T) {
	producer := &fakeProducer{err: errPublish}
	record := makeRecord(topic.OrderStatus.Retry(), 0, 9, kgo.RecordHeader{Key: "x-retry-count", Value: []byte("3")}, kgo.RecordHeader{Key: "x-consumer-group", Value: []byte("g1")})
	client := &fakeConsumerClient{script: []kgo.Fetches{fetchesFor(record)}}

	runConsumer(t, func(ctx context.Context) {
		messaging.ConsumeEventRetryWithClient(ctx, producer, client, "g1.retry", topic.OrderStatus, func(_ context.Context, _ *kgo.Record) error {
			return errHandler
		}, 3)
	}, func() bool { return producer.count() >= 1 })
	assert.Equal(t, []string{topic.OrderStatus.DLQ()}, producer.topics())
	assert.Zero(t, client.commitCount(), "offset must not commit when the DLQ publish fails")
	calls := client.setOffsetCalls()
	require.Len(t, calls, 1)
	assert.Equal(t, kgo.EpochOffset{Epoch: 3, Offset: 9}, calls[0][topic.OrderStatus.Retry()][0])
}

func TestConsumeEventBatch_RetryPublishFailure_DoesNotCommitAndRewindsEarliest(t *testing.T) {
	producer := &fakeProducer{err: errPublish}
	r1 := makeRecord(topic.EmailVerification.Primary, 0, 10)
	r2 := makeRecord(topic.EmailVerification.Primary, 0, 11)
	client := &fakeConsumerClient{script: []kgo.Fetches{fetchesFor(r1, r2)}}

	runConsumer(t, func(ctx context.Context) {
		messaging.ConsumeEventBatchWithClient(ctx, producer, client, "g-batch", topic.EmailVerification, func(_ context.Context, _ []*kgo.Record) error {
			return errHandler
		})
	}, func() bool { return producer.count() >= 1 })
	assert.Zero(t, client.commitCount(), "batch offset must not commit when a retry publish fails")
	calls := client.setOffsetCalls()
	require.Len(t, calls, 1)
	assert.Equal(t, kgo.EpochOffset{Epoch: 3, Offset: 10}, calls[0][topic.EmailVerification.Primary][0],
		"rewind must target the earliest failed record in the partition")
}

func TestConsumeEventBatch_MultiPartitionPublishFailure_RewindsEachPartition(t *testing.T) {
	producer := &fakeProducer{err: errPublish}
	r1 := makeRecord(topic.EmailVerification.Primary, 0, 10)
	r2 := makeRecord(topic.EmailVerification.Primary, 1, 20)
	r3 := makeRecord(topic.EmailVerification.Primary, 1, 21)
	fetch := kgo.Fetches{{Topics: []kgo.FetchTopic{{
		Topic: topic.EmailVerification.Primary,
		Partitions: []kgo.FetchPartition{
			{Partition: 0, Records: []*kgo.Record{r1}},
			{Partition: 1, Records: []*kgo.Record{r2, r3}},
		},
	}}}}
	client := &fakeConsumerClient{script: []kgo.Fetches{fetch}}

	runConsumer(t, func(ctx context.Context) {
		messaging.ConsumeEventBatchWithClient(ctx, producer, client, "g-batch", topic.EmailVerification, func(_ context.Context, _ []*kgo.Record) error {
			return errHandler
		})
	}, func() bool { return producer.count() >= 1 })

	assert.Zero(t, client.commitCount())
	calls := client.setOffsetCalls()
	require.Len(t, calls, 1)
	assert.Equal(t, kgo.EpochOffset{Epoch: 3, Offset: 10}, calls[0][topic.EmailVerification.Primary][0])
	assert.Equal(t, kgo.EpochOffset{Epoch: 3, Offset: 20}, calls[0][topic.EmailVerification.Primary][1],
		"rewind must target the earliest failed record per partition")
}

func TestConsumeEventBatch_RetryPublishSuccess_Commits(t *testing.T) {
	producer := &fakeProducer{}
	r1 := makeRecord(topic.EmailVerification.Primary, 0, 10)
	r2 := makeRecord(topic.EmailVerification.Primary, 0, 11)
	client := &fakeConsumerClient{script: []kgo.Fetches{fetchesFor(r1, r2)}}

	runConsumer(t, func(ctx context.Context) {
		messaging.ConsumeEventBatchWithClient(ctx, producer, client, "g-batch", topic.EmailVerification, func(_ context.Context, _ []*kgo.Record) error {
			return errHandler
		})
	}, func() bool { return client.commitCount() >= 1 })
	assert.Equal(t, 2, producer.count())
	assert.Empty(t, client.setOffsetCalls())
}

// TestStopSignalDuringSendKeepsFinishedWork stops the worker while an email is
// being sent. The send succeeds, so its marker and offset must still be stored.
func TestStopSignalDuringSendKeepsFinishedWork(t *testing.T) {
	record := makeRecord(topic.EmailVerification.Primary, 0, 7, kgo.RecordHeader{Key: "x-idempotency-key", Value: []byte("mail-9")})
	client := &fakeConsumerClient{script: []kgo.Fetches{fetchesFor(record)}}
	marked := map[string]bool{}
	usecase := deliveryFake{&mock.IdempotencyUsecaseMock{
		InsertIfNotExistsFunc: func(ctx context.Context, key, _, _ string, _ int32, _ int64) (bool, error) {
			if ctx.Err() != nil {
				return false, ctx.Err()
			}
			marked[key] = true
			return true, nil
		},
	}, marked}
	ctx, stop := context.WithCancel(context.Background())
	handler := messaging.IdempotencyHandlerSinglePostInsert(usecase, consumergroup.EmailVerificationSend, func(context.Context, *kgo.Record) error {
		stop()
		return nil
	})
	messaging.ConsumeEventSingleWithClient(ctx, &fakeProducer{}, client, consumergroup.EmailVerificationSend, topic.EmailVerification, handler)
	require.True(t, marked["mail-9"])
	require.Equal(t, 1, client.commitCount())
}

func TestStopSignalDuringBatchKeepsFinishedWork(t *testing.T) {
	client := &fakeConsumerClient{script: []kgo.Fetches{fetchesFor(makeRecord(topic.OrderStatus.Primary, 0, 7))}}
	ctx, stop := context.WithCancel(context.Background())
	messaging.ConsumeEventBatchWithClient(ctx, &fakeProducer{}, client, consumergroup.OrderStatusSend, topic.OrderStatus, func(context.Context, []*kgo.Record) error {
		stop()
		return nil
	})
	require.Equal(t, 1, client.commitCount())
}

func TestRetryWithoutTargetGroupGoesToDLQ(t *testing.T) {
	record := makeRecord(topic.EmailVerification.Retry(), 0, 3)
	client := &fakeConsumerClient{script: []kgo.Fetches{fetchesFor(record)}}
	producer := &fakeProducer{}
	handled := false
	runConsumer(t, func(ctx context.Context) {
		messaging.ConsumeEventRetryWithClient(ctx, producer, client, "g1.retry", topic.EmailVerification, func(context.Context, *kgo.Record) error {
			handled = true
			return nil
		}, 3)
	}, func() bool { return client.commitCount() == 1 })
	require.False(t, handled, "a retry that names no group must not run")
	require.Equal(t, []string{topic.EmailVerification.DLQ()}, producer.topics())
}

type brokenMarkers struct{ *mock.IdempotencyUsecaseMock }

func (brokenMarkers) IsMarked(context.Context, string, string) (bool, error) {
	return false, errHandler
}

func TestUnreadableDeliveryMarkerStopsTheSend(t *testing.T) {
	sent := false
	handler := messaging.IdempotencyHandlerSinglePostInsert(brokenMarkers{&mock.IdempotencyUsecaseMock{}}, "g1", func(context.Context, *kgo.Record) error {
		sent = true
		return nil
	})
	require.ErrorIs(t, handler(context.Background(), recordWithKey("mail-1")), errHandler)
	require.False(t, sent, "an email must not go out while its marker is unreadable")
}
