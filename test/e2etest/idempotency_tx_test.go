package e2etest

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"testing"
	"time"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/constant/consumergroup"
	"github.com/Hidayathamir/storee/pkg/constant/topic"
	"github.com/stretchr/testify/require"
	"github.com/twmb/franz-go/pkg/kgo"
)

// produceWithKey publishes one record carrying an x-idempotency-key header,
// mirroring what the outbox producer stamps on real events.
func produceWithKey(t *testing.T, topicName string, payload any, key string, headers ...kgo.RecordHeader) {
	t.Helper()

	body, err := json.Marshal(payload)
	require.NoError(t, err)

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	// The reason the host test connects to the published dev port is because the containers advertise kafka:29092, which only resolves inside Compose.
	seed := "127.0.0.1:19093"
	client, err := kgo.NewClient(kgo.SeedBrokers(seed), kgo.AllowAutoTopicCreation())
	require.NoError(t, err)
	defer client.Close()

	record := &kgo.Record{
		Topic: topicName,
		// The reason all records share one key is because the tests rely on the order inside one partition.
		Key:     []byte("idem-tx"),
		Value:   body,
		Headers: append(headers, kgo.RecordHeader{Key: "x-idempotency-key", Value: []byte(key)}),
	}
	require.NoError(t, client.ProduceSync(ctx, record).FirstErr())
}

// verificationTokensFor returns the verification tokens in every Mailpit
// message addressed to `to` (email_helper_test.go's list shape; Mailpit
// hides the Message-ID header, so the token stands in for it).
func verificationTokensFor(to string) []string {
	res, err := http.Get(mailpitAPIURL + "/messages")
	if err != nil {
		return nil
	}
	defer func() { _ = res.Body.Close() }()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return nil
	}
	resp := mailpitMessagesResponse{}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil
	}
	var tokens []string
	for _, m := range resp.Messages {
		if m.Subject != "Verify your email address" {
			continue
		}
		matched := false
		for _, r := range m.To {
			if r.Address == to {
				matched = true
				break
			}
		}
		if !matched {
			continue
		}
		if match := verificationTokenRe.FindStringSubmatch(m.Snippet); len(match) == 2 {
			tokens = append(tokens, match[1])
		}
	}
	return tokens
}

// retryTopicDrained reports whether the retry topic has gone quiet for
// records carrying key, i.e. the retry group has burned its retries and
// routed the record to the DLQ. It polls with a fresh group from earliest
// and requires a quiet window after the last sighting of the key.
func retryTopicDrained(t *testing.T, retryTopic, key string) bool {
	t.Helper()

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	seed := "127.0.0.1:19093"
	client, err := kgo.NewClient(
		kgo.SeedBrokers(seed), kgo.AllowAutoTopicCreation(),
		kgo.ConsumerGroup("idem-tx-drain-"+key),
		kgo.ConsumeTopics(retryTopic),
		kgo.DisableAutoCommit(),
		kgo.ConsumeResetOffset(kgo.NewOffset().At(0)),
	)
	require.NoError(t, err)
	defer client.Close()

	// Any record with our key, at any retry-count, means the retry loop is
	// still alive. A 6s quiet window (longer than the poll cadence) after
	// the last sighting means the record reached the DLQ.
	lastSeen := time.Now()
	seen := false
	deadline := time.Now().Add(45 * time.Second)
	for time.Now().Before(deadline) {
		fetches := client.PollFetches(ctx)
		for _, rec := range fetches.Records() {
			if rec.Topic == retryTopic && hasIdempotencyKey(rec, key) {
				seen = true
				lastSeen = time.Now()
			}
		}
		if seen && time.Since(lastSeen) > 6*time.Second {
			return true
		}
	}
	return false
}

func hasIdempotencyKey(record *kgo.Record, key string) bool {
	for _, header := range record.Headers {
		if header.Key == "x-idempotency-key" {
			return string(header.Value) == key
		}
	}
	return false
}

func countDedupeRow(t *testing.T, key, group string) int64 {
	t.Helper()

	var n int64
	require.NoError(t, db.Model(&entity.MessageIdempotency{}).
		Where("idempotency_key = ? AND consumer_group = ?", key, group).Count(&n).Error)
	return n
}

func countNotifications(t *testing.T, userID, orderID int64) int64 {
	t.Helper()

	var n int64
	require.NoError(t, db.Model(&entity.Notification{}).
		Where("user_id = ? AND order_id = ?", userID, orderID).Count(&n).Error)
	return n
}

func waitForCondition(t *testing.T, what string, cond func() bool) {
	t.Helper()

	deadline := time.Now().Add(30 * time.Second)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(250 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for %s", what)
}

// TestIdempotencyTx_OrderStatusRollbackThenRedeliveryExecutesOnce is leg A:
// a delivery that fails inside the de-dup tx (FK violation on a missing user,
// retryable) rolls back BOTH rows. The failed delivery is republished to the
// retry topic with the same key, so the test waits for the retry-group copy
// to drain to the DLQ (x-retry-count reaches max_retries) before seeding;
// only then does it produce a fresh key to the primary topic, twice, and
// assert exactly one notification + one primary-scoped de-dup row. Every
// dedupe count is scoped by consumer_group (the 54640af lesson).
func TestIdempotencyTx_OrderStatusRollbackThenRedeliveryExecutesOnce(t *testing.T) {
	ClearAll()

	const missingUserID int64 = 999101
	const missingOrderID int64 = 999102
	key := fmt.Sprintf("idem-a-%d", time.Now().UnixNano())
	event := dto.OrderStatusEvent{UserID: missingUserID, OrderID: missingOrderID, Status: entity.OrderStatusPaid}

	produceWithKey(t, topic.OrderStatus.Primary, event, key)

	// The failing delivery is republished to the retry topic and burns its
	// retries there (each attempt rolls back). Drain it before seeding so
	// the seeded redelivery below cannot race the retry copy for the unique
	// (user_id, order_id, type) notification row.
	waitForCondition(t, "retry copies to drain to DLQ", func() bool {
		return retryTopicDrained(t, topic.OrderStatus.Retry(), key)
	})
	require.EqualValues(t, 0, countNotifications(t, missingUserID, missingOrderID),
		"failed delivery must not leave a notification")
	require.EqualValues(t, 0, countDedupeRow(t, key, consumergroup.OrderStatusSend),
		"rolled-back delivery must not leave a de-dup row under order.status.send")
	require.EqualValues(t, 0, countDedupeRow(t, key, consumergroup.OrderStatusSendRetry),
		"rolled-back retry deliveries must not leave a de-dup row")

	// Seed the FK targets, then redeliver the same key twice.
	require.NoError(t, db.Create(&entity.User{
		ID: missingUserID, Username: "idem_tx_user", Password: "probe",
		Name: "Idem TX", Email: "idem_tx@example.com",
	}).Error)
	require.NoError(t, db.Create(&entity.Address{
		ID: missingOrderID, UserID: missingUserID, RecipientName: "Idem TX",
		Phone: "0800000000", Label: "home", Province: "P", City: "P",
		District: "P", PostalCode: "00000", Detail: "probe",
	}).Error)
	require.NoError(t, db.Create(&entity.Order{
		Checkout: &entity.Checkout{UserID: missingUserID},
		ID:       missingOrderID, UserID: missingUserID, AddressID: missingOrderID,
		Status: entity.OrderStatusPaid, ExpiresAt: time.Now().Add(time.Hour),
	}).Error)
	defer func() {
		db.Delete(&entity.Notification{}, "user_id = ? AND order_id = ?", missingUserID, missingOrderID)
		db.Delete(&entity.Order{}, "id = ?", missingOrderID)
		db.Delete(&entity.Address{}, "id = ?", missingOrderID)
		db.Delete(&entity.User{}, "id = ?", missingUserID)
	}()

	// Fresh key for the seeded proof: the drained key's retry copies are
	// done, but reusing it would still race offset timing. Two deliveries
	// under one key must execute exactly once.
	key = fmt.Sprintf("idem-seed-%d", time.Now().UnixNano())
	produceWithKey(t, topic.OrderStatus.Primary, event, key)
	produceWithKey(t, topic.OrderStatus.Primary, event, key)

	waitForCondition(t, "notification after redelivery", func() bool {
		return countNotifications(t, missingUserID, missingOrderID) == 1
	})
	waitForCondition(t, "scoped de-dup row after redelivery", func() bool {
		return countDedupeRow(t, key, consumergroup.OrderStatusSend) == 1
	})
	require.EqualValues(t, 1, countNotifications(t, missingUserID, missingOrderID))
	require.EqualValues(t, 1, countDedupeRow(t, key, consumergroup.OrderStatusSend))
}

// TestIdempotencyTx_OrderStatusRetrySharesDedupe is the retry-group leg: a
// retry delivery dedupes under the logical group, so a record that already
// succeeded has no second effect, whichever topic brings it.
func TestIdempotencyTx_OrderStatusRetrySharesDedupe(t *testing.T) {
	ClearAll()
	registerDefaultUser(t)
	user := GetFirstUser(t)

	// Minimal order row so the notification FK passes.
	const orderID int64 = 999201
	require.NoError(t, db.Create(&entity.Address{
		ID: orderID, UserID: user.ID, RecipientName: user.Name,
		Phone: "0800000000", Label: "home", Province: "P", City: "P",
		District: "P", PostalCode: "00000", Detail: "probe",
	}).Error)
	require.NoError(t, db.Create(&entity.Order{
		Checkout: &entity.Checkout{UserID: user.ID},
		ID:       orderID, UserID: user.ID, AddressID: orderID,
		Status: entity.OrderStatusPaid, ExpiresAt: time.Now().Add(time.Hour),
	}).Error)
	defer func() {
		db.Delete(&entity.Notification{}, "user_id = ? AND order_id = ?", user.ID, orderID)
		db.Delete(&entity.Order{}, "id = ?", orderID)
		db.Delete(&entity.Address{}, "id = ?", orderID)
	}()

	key := fmt.Sprintf("idem-r-%d", time.Now().UnixNano())
	event := dto.OrderStatusEvent{UserID: user.ID, OrderID: orderID, Status: entity.OrderStatusPaid}
	target := kgo.RecordHeader{Key: "x-consumer-group", Value: []byte(consumergroup.OrderStatusSend)}
	produceWithKey(t, topic.OrderStatus.Retry(), event, key, target)
	waitForCondition(t, "logical-group de-dup row", func() bool {
		return countDedupeRow(t, key, consumergroup.OrderStatusSend) == 1
	})
	produceWithKey(t, topic.OrderStatus.Retry(), event, key, target)
	produceWithKey(t, topic.OrderStatus.Primary, event, key)

	// The reason a later event is awaited is because both topics must have moved past the duplicates before the counts mean anything.
	produceWithKey(t, topic.OrderStatus.Retry(), event, key+"-last-r", target)
	produceWithKey(t, topic.OrderStatus.Primary, event, key+"-last-p")
	waitForCondition(t, "events after the duplicates", func() bool {
		return countDedupeRow(t, key+"-last-r", consumergroup.OrderStatusSend) == 1 &&
			countDedupeRow(t, key+"-last-p", consumergroup.OrderStatusSend) == 1
	})
	require.EqualValues(t, 1, countNotifications(t, user.ID, orderID))
	require.EqualValues(t, 1, countDedupeRow(t, key, consumergroup.OrderStatusSend))
	require.EqualValues(t, 0, countDedupeRow(t, key, consumergroup.OrderStatusSendRetry))
}

// TestIdempotencyTx_EmailSentOnce is leg B: a handler error writes no de-dup
// row, a success writes the marker, and a duplicate after the marker does not
// send a second mail.
func TestIdempotencyTx_EmailSentOnce(t *testing.T) {
	ClearAll()
	registerUser(t, "idemtxmail", "secret123456", "Idem TX Mail")
	user := findUserByUsername(t, "idemtxmail")

	run := time.Now().UnixNano()
	badKey := fmt.Sprintf("idem-b-bad-%d", run)
	produceWithKey(t, topic.EmailVerification.Primary, dto.EmailVerificationEvent{
		UserID: user.ID, Email: "bad@example.com", Name: "Bad",
	}, badKey)

	// The reason the recipient is new is because the registration mail must not count.
	recipient := fmt.Sprintf("idemtx-%d@example.com", run)
	lastRecipient := "last-" + recipient
	key := fmt.Sprintf("idem-b-%d", run)
	event := dto.EmailVerificationEvent{UserID: user.ID, Email: recipient, Name: user.Name, Token: "abcdef0123456789"}
	produceWithKey(t, topic.EmailVerification.Primary, event, key)
	produceWithKey(t, topic.EmailVerification.Primary, event, key)
	event.Email = lastRecipient
	produceWithKey(t, topic.EmailVerification.Primary, event, key+"-last")

	waitForCondition(t, "mail after the duplicate", func() bool {
		return len(verificationTokensFor(lastRecipient)) == 1
	})
	require.Len(t, verificationTokensFor(recipient), 1, "a duplicate delivery must not send a second mail")
	require.EqualValues(t, 1, countDedupeRow(t, key, consumergroup.EmailVerificationSend))
	require.EqualValues(t, 0, countDedupeRow(t, badKey, consumergroup.EmailVerificationSend), "a failed send must write no de-dup row")
}
