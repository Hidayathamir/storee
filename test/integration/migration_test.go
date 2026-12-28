package integration_test

import (
	"os"
	"strings"
	"testing"

	"github.com/Hidayathamir/storee/internal/testkit"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestIdempotencyDowngradePostgres(t *testing.T) {
	_, db := testkit.DisposableSchema(t)
	content, err := os.ReadFile("../../db/migrations/20261128090000_add_consumer_group_to_message_idempotency.sql")
	require.NoError(t, err)
	up, down, ok := strings.Cut(string(content), "-- +migrate Down")
	require.True(t, ok)
	apply := func(statements string) {
		t.Helper()
		require.NoError(t, db.Transaction(func(tx *gorm.DB) error { return tx.Exec(statements).Error }))
	}
	rows := func(query string) (got []string) {
		t.Helper()
		require.NoError(t, db.Raw(query).Scan(&got).Error)
		return got
	}
	apply("CREATE TABLE message_idempotency (idempotency_key varchar(36) PRIMARY KEY, topic varchar(255) NOT NULL, partition integer NOT NULL, record_offset bigint NOT NULL, processed_at timestamptz NOT NULL DEFAULT now())")
	insert := "INSERT INTO message_idempotency(idempotency_key, consumer_group, topic, partition, record_offset) VALUES "
	apply(up)
	apply(insert + "('42', 'notify', 'image.liked', 0, 5), ('42', 'count', 'image.liked', 0, 5), ('43', 'notify', 'image.liked', 0, 6)")
	apply(down)
	require.Equal(t, []string{"42", "43"}, rows("SELECT idempotency_key FROM message_idempotency ORDER BY 1"))
	archive := "SELECT idempotency_key || ' ' || consumer_group FROM message_idempotency_group_archive ORDER BY 1"
	require.Equal(t, []string{"42 count", "42 notify", "43 notify"}, rows(archive))
	require.Error(t, db.Exec("INSERT INTO message_idempotency(idempotency_key, topic, partition, record_offset) VALUES ('42', 'x', 0, 0)").Error)

	apply(up)
	apply(insert + "('44', 'count', 'image.liked', 0, 7), ('44', 'notify', 'image.liked', 0, 7)")
	apply(down)
	require.Len(t, rows("SELECT idempotency_key FROM message_idempotency"), 3)
	require.Len(t, rows(archive), 7)
}
