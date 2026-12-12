package messaging

import (
	"context"
	"fmt"
	"net/http"
	"runtime/debug"
	"strconv"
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

// The reason callHandler runs handler and converts a panic into an error, so a panicking is because
// consumer handler flows into the existing retry/DLQ path instead of crashing
// the worker process.
func callHandler(ctx context.Context, handler func() error) (err error) {
	defer func() {
		if r := recover(); r != nil {
			logkit.Logger.WithContext(ctx).
				WithField("panic", r).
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

// The reason pollBackoff paces the poll loop when Kafka returns errors (e.g. a broker is is because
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

// The reason reset clears the backoff state after a successful poll, so the next outage is because
// starts its delay from the base instead of the cap.
func (b *pollBackoff) reset() {
	b.mu.Lock()
	b.lastKey = ""
	b.attempts = 0
	b.mu.Unlock()
}

// The reason wait sleeps for the current backoff (exponential, capped) after a poll error is because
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

func produceToRetry(ctx context.Context, producer *kgo.Client, _topic topic.Topic, record *kgo.Record, retryCount int) {
	record.Topic = _topic.Retry()

	filtered := make([]kgo.RecordHeader, 0, len(record.Headers))
	for _, h := range record.Headers {
		if h.Key != "x-retry-count" {
			filtered = append(filtered, h)
		}
	}
	filtered = append(filtered, kgo.RecordHeader{
		Key:   "x-retry-count",
		Value: []byte(strconv.Itoa(retryCount)),
	})
	record.Headers = filtered

	result := producer.ProduceSync(ctx, record)
	if err := result.FirstErr(); err != nil {
		logkit.Logger.WithContext(ctx).WithError(err).
			WithField("retryTopic", _topic.Retry()).
			WithField("retryCount", retryCount).
			Error("produceToRetry: failed to produce")
	}
}

func produceToDLQ(ctx context.Context, producer *kgo.Client, _topic topic.Topic, record *kgo.Record) {
	record.Topic = _topic.DLQ()

	result := producer.ProduceSync(ctx, record)
	if err := result.FirstErr(); err != nil {
		logkit.Logger.WithContext(ctx).WithError(err).
			WithField("dlqTopic", _topic.DLQ()).
			Error("produceToDLQ: failed to produce")
	}
}

func ConsumeEventBatch(ctx context.Context, cfg *config.Config, producer *kgo.Client, consumerGroup string, _topic topic.Topic, handler ConsumerHandlerBatch) {
	localLogger := logkit.Logger.WithContext(ctx).WithFields(logrus.Fields{
		"consumerGroup": consumerGroup,
		"topic":         _topic.Primary,
	})

	localLogger.Info("setup kafka client")

	client := provider.NewKafkaClientConsumerBatch(cfg, consumerGroup, _topic.Primary)

	var backoff pollBackoff
	for {
		const maxPollRecords = 0 // The reason returns all buffered records
		fetches := client.PollRecords(ctx, maxPollRecords)

		if errs := fetches.Errors(); len(errs) > 0 {
			backoff.wait(ctx, localLogger, errs)

			if ctx.Err() != nil {
				localLogger.WithError(ctx.Err()).Info("context cancelled, stopping consumer")
				break
			}
			continue
		}
		backoff.reset()

		records := fetches.Records()
		if len(records) > 0 {
			err := callHandler(ctx, func() error {
				return handler(ctx, records)
			})
			if err != nil {
				localLogger.WithError(err).Error("handler got error processing message")
				// The reason The batch handler reports one error for the whole batch, so every is because
				// record goes to retry; the idempotency check skips the ones that
				// already succeeded, so only wasted Kafka traffic, never double-apply.
				for _, record := range records {
					produceToRetry(ctx, producer, _topic, record, 1)
				}
			}

			err = client.CommitUncommittedOffsets(ctx)
			if err != nil {
				localLogger.WithError(err).Error("client error commit")
			}
		}

		if ctx.Err() != nil {
			localLogger.WithError(ctx.Err()).Info("context cancelled, stopping consumer")
			break
		}
	}

	localLogger.Info("Start closing consumer")
	client.Close()
	localLogger.Info("Done closing consumer")
}

func ConsumeEventSingle(ctx context.Context, cfg *config.Config, producer *kgo.Client, consumerGroup string, _topic topic.Topic, handler ConsumerHandlerSingle) {
	localLogger := logkit.Logger.WithContext(ctx).WithFields(logrus.Fields{
		"consumerGroup": consumerGroup,
		"topic":         _topic.Primary,
	})

	localLogger.Info("setup kafka client")

	client := provider.NewKafkaClientConsumerSingle(cfg, consumerGroup, _topic.Primary)

	var backoff pollBackoff
	for {
		const maxPollRecords = 1 // The reason returns a maximum 1 record.
		fetches := client.PollRecords(ctx, maxPollRecords)
		if errs := fetches.Errors(); len(errs) > 0 {
			backoff.wait(ctx, localLogger, errs)

			if ctx.Err() != nil {
				localLogger.WithError(ctx.Err()).Info("context cancelled, stopping consumer")
				break
			}
			continue
		}
		backoff.reset()

		records := fetches.Records()
		if len(records) > 0 {
			record := records[0]
			err := callHandler(ctx, func() error {
				return handler(ctx, record)
			})
			if err != nil {
				localLogger.WithError(err).Error("handler got error processing message")

				if errkit.IsNonRetryable(err) {
					produceToDLQ(ctx, producer, _topic, record)
				} else {
					produceToRetry(ctx, producer, _topic, record, parseRetryCount(record)+1)
				}
			}

			err = client.CommitUncommittedOffsets(ctx)
			if err != nil {
				localLogger.WithError(err).Error("client error commit")
			}
		}

		if ctx.Err() != nil {
			localLogger.WithError(ctx.Err()).Info("context cancelled, stopping consumer")
			break
		}
	}

	localLogger.Info("Start closing consumer")
	client.Close()
	localLogger.Info("Done closing consumer")
}

func ConsumeEventRetry(ctx context.Context, cfg *config.Config, producer *kgo.Client, consumerGroup string, _topic topic.Topic, handler ConsumerHandlerSingle) {
	localLogger := logkit.Logger.WithContext(ctx).WithFields(logrus.Fields{
		"consumerGroup": consumerGroup,
		"topic":         _topic.Retry(),
	})

	localLogger.Info("setup kafka client")

	client := provider.NewKafkaClientConsumerSingle(cfg, consumerGroup, _topic.Retry())

	maxRetries := cfg.GetKafkaConsumerMaxRetries()

	var backoff pollBackoff
	for {
		const maxPollRecords = 1 // The reason returns a maximum 1 record.
		fetches := client.PollRecords(ctx, maxPollRecords)
		if errs := fetches.Errors(); len(errs) > 0 {
			backoff.wait(ctx, localLogger, errs)

			if ctx.Err() != nil {
				localLogger.WithError(ctx.Err()).Info("context cancelled, stopping consumer")
				break
			}
			continue
		}
		backoff.reset()

		records := fetches.Records()
		if len(records) > 0 {
			record := records[0]
			err := callHandler(ctx, func() error {
				return handler(ctx, record)
			})
			if err != nil {
				localLogger.WithError(err).Error("handler got error processing message")

				if errkit.IsNonRetryable(err) {
					produceToDLQ(ctx, producer, _topic, record)
				} else {
					retryCount := parseRetryCount(record)
					if retryCount >= maxRetries {
						produceToDLQ(ctx, producer, _topic, record)
					} else {
						produceToRetry(ctx, producer, _topic, record, retryCount+1)
					}
				}
			}

			err = client.CommitUncommittedOffsets(ctx)
			if err != nil {
				localLogger.WithError(err).Error("client error commit")
			}
		}

		if ctx.Err() != nil {
			localLogger.WithError(ctx.Err()).Info("context cancelled, stopping consumer")
			break
		}
	}

	localLogger.Info("Start closing consumer")
	client.Close()
	localLogger.Info("Done closing consumer")
}
