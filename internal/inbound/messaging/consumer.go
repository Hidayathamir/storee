package messaging

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"runtime/debug"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/provider"
	"github.com/Hidayathamir/storee/pkg/constant/topic"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/sirupsen/logrus"
	"github.com/twmb/franz-go/pkg/kgo"
)

type ConsumerHandlerBatch func(ctx context.Context, records []*kgo.Record) error

type ConsumerHandlerSingle func(ctx context.Context, record *kgo.Record) error

// Producer is the retry/DLQ publish seam. *kgo.Client satisfies it; tests
// substitute a failing producer without a live broker.
type Producer interface {
	ProduceSync(ctx context.Context, rs ...*kgo.Record) kgo.ProduceResults
}

// ConsumerClient is the poll/commit/rewind seam. *kgo.Client satisfies it;
// tests substitute a scripted consumer without a live broker.
type ConsumerClient interface {
	PollRecords(ctx context.Context, maxPollRecords int) kgo.Fetches
	CommitUncommittedOffsets(ctx context.Context) error
	SetOffsets(setOffsets map[string]map[int32]kgo.EpochOffset)
	Close()
}

// callHandler runs handler and converts a panic into an error, so a panicking
// consumer handler flows into the existing retry/DLQ path instead of crashing
// the worker process.
func callHandler(ctx context.Context, handler func() error) (err error) {
	defer func() {
		if r := recover(); r != nil {
			logkit.Logger.WithContext(ctx).
				WithField("panic_type", fmt.Sprintf("%T", r)).
				WithField("stack", string(debug.Stack())).
				Error("handler panicked")
			err = errkit.SetCode(
				errkit.Wrap(errkit.WrapNonRetryable(fmt.Errorf("panic: %v", r)), "callHandler"),
				http.StatusInternalServerError,
			)
		}
	}()
	return handler()
}

func parseRetryCount(record *kgo.Record) int {
	result := 0
	for _, h := range record.Headers {
		if h.Key == "x-retry-count" {
			n, err := strconv.Atoi(string(h.Value))
			if err == nil {
				result = n
			}
		}
	}
	return result
}

// pollBackoff paces the poll loop when Kafka returns errors (e.g. a broker is
// down or a topic is unknown). Without it the loop spins with no delay, logging
// every error at full speed and pinning a CPU core while flooding the log file.
// It also collapses duplicate errors so a persistent outage logs once per change
// instead of once per iteration.
type pollBackoff struct {
	mu       sync.Mutex
	lastKey  string
	attempts uint
}

const (
	pollBackoffBase = 100 * time.Millisecond
	pollBackoffMax  = 10 * time.Second
)

// reset clears the backoff state after a successful poll, so the next outage
// starts its delay from the base instead of the cap.
func (b *pollBackoff) reset() {
	b.mu.Lock()
	b.lastKey = ""
	b.attempts = 0
	b.mu.Unlock()
}

// wait sleeps for the current backoff (exponential, capped) after a poll error.
// It logs an error only when the failure changes, and stops early if the context
// is cancelled.
func (b *pollBackoff) wait(ctx context.Context, logger *logrus.Entry, errs []kgo.FetchError) {
	b.mu.Lock()
	key := ""
	if len(errs) > 0 {
		key = errs[0].Err.Error()
	}
	changed := key != b.lastKey
	b.lastKey = key
	b.attempts++
	shift := b.attempts - 1
	if shift > 6 {
		shift = 6
	}
	delay := pollBackoffBase << shift
	if delay > pollBackoffMax {
		delay = pollBackoffMax
	}
	b.mu.Unlock()

	if changed {
		for _, e := range errs {
			logger.WithError(e.Err).WithField("topic", e.Topic).Error("error client poll fetch")
		}
	}

	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
	case <-timer.C:
	}
}

// snapshotOffset captures the record's fetch position before any publish
// mutates the record (topic, headers, and ProduceSync's own offset rewrite on
// success), so a failed publish can rewind the consumer to redeliver it.
func snapshotOffset(record *kgo.Record) kgo.EpochOffset {
	return kgo.EpochOffset{Epoch: record.LeaderEpoch, Offset: record.Offset}
}

// rewindOffsets seeks each affected partition back to its earliest failed
// record. Polling already advanced the consumer head past those records, so
// skipping the commit alone would let the next successful commit jump over
// them and lose them anyway.
func rewindOffsets(client ConsumerClient, consumeTopic string, offsets map[int32]kgo.EpochOffset) {
	if len(offsets) == 0 {
		return
	}
	client.SetOffsets(map[string]map[int32]kgo.EpochOffset{consumeTopic: offsets})
}

func logicalConsumerGroup(group string) string {
	return strings.TrimSuffix(group, ".retry")
}

func recordHeader(record *kgo.Record, key string) string {
	for _, h := range record.Headers {
		if h.Key == key {
			return string(h.Value)
		}
	}
	return ""
}

func recordConsumerGroup(record *kgo.Record, fallback string) string {
	if target := strings.TrimSpace(recordHeader(record, "x-consumer-group")); target != "" {
		return logicalConsumerGroup(target)
	}
	return logicalConsumerGroup(fallback)
}

func setRecordHeader(record *kgo.Record, key, value string) {
	for i := range record.Headers {
		if record.Headers[i].Key == key {
			record.Headers[i].Value = []byte(value)
			return
		}
	}
	record.Headers = append(record.Headers, kgo.RecordHeader{Key: key, Value: []byte(value)})
}

func produceToRetry(ctx context.Context, producer Producer, _topic topic.Topic, record *kgo.Record, retryCount int, consumerGroup string) error {
	target := logicalConsumerGroup(consumerGroup)
	record.Topic = _topic.Retry()

	filtered := make([]kgo.RecordHeader, 0, len(record.Headers)+2)
	for _, h := range record.Headers {
		if h.Key != "x-retry-count" && h.Key != "x-consumer-group" {
			filtered = append(filtered, h)
		}
	}
	filtered = append(filtered, kgo.RecordHeader{
		Key:   "x-consumer-group",
		Value: []byte(target),
	})
	filtered = append(filtered, kgo.RecordHeader{
		Key:   "x-retry-count",
		Value: []byte(strconv.Itoa(retryCount)),
	})
	record.Headers = filtered

	result := producer.ProduceSync(ctx, record)
	if err := result.FirstErr(); err != nil {
		logkit.Logger.WithContext(ctx).WithError(err).
			WithField("retry_topic", _topic.Retry()).
			WithField("retry_count", retryCount).
			Error("produceToRetry: failed to produce")
		return errkit.AddFuncName(err, "messaging.produceToRetry")
	}
	return nil
}

func produceToDLQ(ctx context.Context, producer Producer, _topic topic.Topic, record *kgo.Record, consumerGroup string) error {
	record.Topic = _topic.DLQ()
	setRecordHeader(record, "x-consumer-group", logicalConsumerGroup(consumerGroup))

	result := producer.ProduceSync(ctx, record)
	if err := result.FirstErr(); err != nil {
		logkit.Logger.WithContext(ctx).WithError(err).
			WithField("dlq_topic", _topic.DLQ()).
			Error("produceToDLQ: failed to produce")
		return errkit.AddFuncName(err, "messaging.produceToDLQ")
	}
	return nil
}

// ConsumeEventBatch consumes _topic.Primary in batches, publishing failed
// records to the retry topic and committing offsets only after a successful
// publish. It builds its own consumer client from cfg.
func ConsumeEventBatch(ctx context.Context, cfg *config.Config, producer Producer, consumerGroup string, _topic topic.Topic, handler ConsumerHandlerBatch) {
	client := provider.NewKafkaClientConsumerBatch(cfg, consumerGroup, _topic.Primary)
	consumeEventBatch(ctx, producer, client, consumerGroup, _topic, handler)
}

// ConsumeEventBatchWithClient is ConsumeEventBatch with a caller-supplied
// consumer client. It exists so the poll/commit/rewind loop is testable
// without a live broker.
func ConsumeEventBatchWithClient(ctx context.Context, producer Producer, client ConsumerClient, consumerGroup string, _topic topic.Topic, handler ConsumerHandlerBatch) {
	consumeEventBatch(ctx, producer, client, consumerGroup, _topic, handler)
}

func consumeEventBatch(ctx context.Context, producer Producer, client ConsumerClient, consumerGroup string, _topic topic.Topic, handler ConsumerHandlerBatch) {
	localLogger := logkit.Logger.WithContext(ctx).WithFields(logrus.Fields{
		"consumer_group": consumerGroup,
		"topic":          _topic.Primary,
	})

	localLogger.Info("setup kafka client")

	var backoff pollBackoff
	for {
		const maxPollRecords = 0
		fetches := client.PollRecords(ctx, maxPollRecords)
		errs := fetches.Errors()
		if len(errs) == 0 {
			backoff.reset()
		}

		records := fetches.Records()
		if len(records) > 0 {
			// The reason snapshots are taken before publish is because
			// produceToRetry rewrites Topic/Headers on the record, and a successful
			// ProduceSync rewrites Offset.
			snapshots := make(map[int32]kgo.EpochOffset, len(records))
			for _, record := range records {
				if snap, ok := snapshots[record.Partition]; !ok || record.Offset < snap.Offset {
					snapshots[record.Partition] = snapshotOffset(record)
				}
			}

			publishErr := error(nil)
			err := callHandler(ctx, func() error {
				return handler(ctx, records)
			})
			if err != nil {
				localLogger.WithError(err).Error("handler got error processing message")
				if errkit.IsNonRetryable(err) {
					for _, record := range records {
						if perr := produceToDLQ(ctx, producer, _topic, record, consumerGroup); perr != nil {
							publishErr = perr
							break
						}
					}
				} else {
					for _, record := range records {
						if perr := produceToRetry(ctx, producer, _topic, record, 1, consumerGroup); perr != nil {
							publishErr = perr
							break
						}
					}
				}
			}

			if publishErr != nil {
				localLogger.WithError(publishErr).Error("retry publish failed; rewinding batch for redelivery")
				rewindOffsets(client, _topic.Primary, snapshots)
				backoff.wait(ctx, localLogger, nil)
				if ctx.Err() != nil {
					localLogger.WithError(ctx.Err()).Info("context cancelled, stopping consumer")
					break
				}
				continue
			}

			err = commitProcessed(ctx, client)
			if err != nil {
				localLogger.WithError(err).Error("client error commit")
			}
		}

		if len(errs) > 0 {
			backoff.wait(ctx, localLogger, errs)
		}
		if ctx.Err() != nil {
			localLogger.WithError(ctx.Err()).Info("context cancelled, stopping consumer")
			break
		}
		if len(errs) > 0 {
			continue
		}
	}

	localLogger.Info("Start closing consumer")
	client.Close()
	localLogger.Info("Done closing consumer")
}

// ConsumeEventSingle consumes _topic.Primary one record at a time,
// publishing failures to the retry or DLQ topic and committing offsets only
// after a successful publish. It builds its own consumer client from cfg.
func ConsumeEventSingle(ctx context.Context, cfg *config.Config, producer Producer, consumerGroup string, _topic topic.Topic, handler ConsumerHandlerSingle) {
	client := provider.NewKafkaClientConsumerSingle(cfg, consumerGroup, _topic.Primary)
	consumeEventSingle(ctx, producer, client, consumerGroup, _topic, handler, 0, false, _topic.Primary)
}

// ConsumeEventSingleWithClient is ConsumeEventSingle with a caller-supplied
// consumer client. It exists so the poll/commit/rewind loop is testable
// without a live broker.
func ConsumeEventSingleWithClient(ctx context.Context, producer Producer, client ConsumerClient, consumerGroup string, _topic topic.Topic, handler ConsumerHandlerSingle) {
	consumeEventSingle(ctx, producer, client, consumerGroup, _topic, handler, 0, false, _topic.Primary)
}

// recordTimeout bounds each write that records finished work.
const recordTimeout = 3 * time.Second

// finishedWork returns a context for recording work that is already done. A
// stop signal must not cut it, or the next start would do the work again.
func finishedWork(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.WithoutCancel(ctx), recordTimeout)
}

func commitProcessed(ctx context.Context, client ConsumerClient) error {
	ctx, cancel := finishedWork(ctx)
	defer cancel()
	err := client.CommitUncommittedOffsets(ctx)
	if err != nil {
		return errkit.AddFuncName(err, "messaging.commitProcessed")
	}
	return nil
}

func consumeEventSingle(ctx context.Context, producer Producer, client ConsumerClient, consumerGroup string, _topic topic.Topic, handler ConsumerHandlerSingle, maxRetries int, enforceMaxRetries bool, consumeTopic string) {
	localLogger := logkit.Logger.WithContext(ctx).WithFields(logrus.Fields{
		"consumer_group": consumerGroup,
		"topic":          consumeTopic,
	})

	localLogger.Info("setup kafka client")

	var backoff pollBackoff
	for {
		const maxPollRecords = 1
		fetches := client.PollRecords(ctx, maxPollRecords)
		errs := fetches.Errors()
		if len(errs) == 0 {
			backoff.reset()
		}

		records := fetches.Records()
		if len(records) > 0 {
			record := records[0]
			if enforceMaxRetries {
				target := strings.TrimSpace(recordHeader(record, "x-consumer-group"))
				if target != "" && logicalConsumerGroup(target) != logicalConsumerGroup(consumerGroup) {
					err := commitProcessed(ctx, client)
					if err != nil {
						localLogger.WithError(err).Error("client error commit")
					}
					continue
				}
			}
			snapshot := snapshotOffset(record)
			publishErr := error(nil)
			err := callHandler(ctx, func() error {
				if enforceMaxRetries && strings.TrimSpace(recordHeader(record, "x-consumer-group")) == "" {
					return errkit.WrapNonRetryable(errors.New("retry has no target consumer group"))
				}
				return handler(ctx, record)
			})
			if err != nil {
				localLogger.WithError(err).Error("handler got error processing message")

				if errkit.IsNonRetryable(err) {
					publishErr = produceToDLQ(ctx, producer, _topic, record, consumerGroup)
				} else if enforceMaxRetries && parseRetryCount(record) >= maxRetries {
					publishErr = produceToDLQ(ctx, producer, _topic, record, consumerGroup)
				} else {
					publishErr = produceToRetry(ctx, producer, _topic, record, parseRetryCount(record)+1, consumerGroup)
				}
			}

			if publishErr != nil {
				localLogger.WithError(publishErr).Error("retry/DLQ publish failed; rewinding record for redelivery")
				rewindOffsets(client, consumeTopic, map[int32]kgo.EpochOffset{record.Partition: snapshot})
				backoff.wait(ctx, localLogger, nil)
				if ctx.Err() != nil {
					localLogger.WithError(ctx.Err()).Info("context cancelled, stopping consumer")
					break
				}
				continue
			}

			err = commitProcessed(ctx, client)
			if err != nil {
				localLogger.WithError(err).Error("client error commit")
			}
		}

		if len(errs) > 0 {
			backoff.wait(ctx, localLogger, errs)
		}
		if ctx.Err() != nil {
			localLogger.WithError(ctx.Err()).Info("context cancelled, stopping consumer")
			break
		}
		if len(errs) > 0 {
			continue
		}
	}

	localLogger.Info("Start closing consumer")
	client.Close()
	localLogger.Info("Done closing consumer")
}

// ConsumeEventRetry consumes _topic.Retry() one record at a time, routing
// non-retryable errors and exhausted retries to DLQ and committing offsets
// only after a successful publish. It builds its own consumer client from cfg.
func ConsumeEventRetry(ctx context.Context, cfg *config.Config, producer Producer, consumerGroup string, _topic topic.Topic, handler ConsumerHandlerSingle) {
	client := provider.NewKafkaClientConsumerSingle(cfg, consumerGroup, _topic.Retry())
	consumeEventSingle(ctx, producer, client, consumerGroup, _topic, handler, cfg.GetKafkaConsumerMaxRetries(), true, _topic.Retry())
}

// ConsumeEventRetryWithClient is ConsumeEventRetry with a caller-supplied
// consumer client and an explicit maxRetries cap. It exists so the
// poll/commit/rewind loop is testable without a live broker.
func ConsumeEventRetryWithClient(ctx context.Context, producer Producer, client ConsumerClient, consumerGroup string, _topic topic.Topic, handler ConsumerHandlerSingle, maxRetries int) {
	consumeEventSingle(ctx, producer, client, consumerGroup, _topic, handler, maxRetries, true, _topic.Retry())
}
