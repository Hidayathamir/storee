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

// TestSplitOrdersPerShopPostgres migrates old orders: one of one shop, and one
// with items of two shops.
func TestSplitOrdersPerShopPostgres(t *testing.T) {
	_, db := testkit.DisposableSchema(t)
	content, err := os.ReadFile("../../db/migrations/20261229120000_split_orders_per_shop.sql")
	require.NoError(t, err)
	up, down, ok := strings.Cut(string(content), "-- +migrate Down")
	require.True(t, ok)
	apply := func(statements string) error {
		return db.Transaction(func(tx *gorm.DB) error { return tx.Exec(statements).Error })
	}
	rows := func(query string) (got []string) {
		t.Helper()
		require.NoError(t, db.Raw(query).Scan(&got).Error)
		return got
	}
	require.NoError(t, apply(`create table users (id bigserial primary key);
		create table addresses (id bigserial primary key, recipient_name text, phone text, province text, city text, district text, postal_code text, detail text);
		create table orders (id bigserial primary key, user_id bigint not null, address_id bigint not null, total bigint not null, created_at timestamptz not null default now(), updated_at timestamptz not null default now());
		create table order_items (order_id bigint not null, seller_id bigint null);
		create table payments (id bigserial primary key, order_id bigint not null references orders (id));
		create unique index idx_payments_order_id_unique on payments (order_id);
		insert into users select generate_series(1, 3);
		insert into addresses (recipient_name, city) values ('Bob', 'Bandung');
		insert into orders (user_id, address_id, total) values (1, 1, 100), (1, 1, 200);
		insert into order_items values (1, 2), (1, 2), (2, 2), (2, 3);
		insert into payments (order_id) values (2)`))

	require.NoError(t, apply(up))
	require.Equal(t, []string{"1 1 2 Bob", "2 2 none Bob"}, rows("select concat_ws(' ', id, checkout_id, coalesce(seller_id::text, 'none'), delivery_address->>'recipient_name') from orders order by id"))
	require.Equal(t, []string{"1 100", "2 200"}, rows("select concat_ws(' ', id, total) from checkouts order by id"))
	require.Equal(t, []string{"2"}, rows("select checkout_id from payments"))

	require.Equal(t, []string{"3"}, rows("insert into checkouts (user_id) values (1) returning id"), "new checkouts continue after the old ids")
	require.NoError(t, apply("insert into orders (user_id, address_id, total, checkout_id) values (1, 1, 1, 3), (1, 1, 1, 3)"))
	require.ErrorContains(t, apply(down), "more than one order")
	require.NoError(t, apply("delete from orders where id = 4"))
	require.NoError(t, apply(down))
	require.Equal(t, []string{"2"}, rows("select order_id from payments"))
	require.NoError(t, apply(up))
}

// TestRefundsAndReturnsPostgres gives old orders a new deadline and the amount for
// the seller, and does not go back when there are refunds.
func TestRefundsAndReturnsPostgres(t *testing.T) {
	_, db := testkit.DisposableSchema(t)
	content, err := os.ReadFile("../../db/migrations/20261230090000_add_refunds_and_returns.sql")
	require.NoError(t, err)
	up, down, ok := strings.Cut(string(content), "-- +migrate Down")
	require.True(t, ok)
	apply := func(statements string) error {
		return db.Transaction(func(tx *gorm.DB) error { return tx.Exec(statements).Error })
	}
	rows := func(query string) (got []string) {
		t.Helper()
		require.NoError(t, db.Raw(query).Scan(&got).Error)
		return got
	}
	require.NoError(t, apply(`create table users (id bigserial primary key);
		create table vouchers (id bigserial primary key, seller_id bigint null);
		create table orders (id bigserial primary key, seller_id bigint null, voucher_id bigint null, total bigint not null, discount_amount bigint not null,
			expires_at timestamptz not null default now() - interval '365 days', status varchar not null constraint orders_status_check check (status in ('pending_payment', 'paid', 'cancelled', 'shipped', 'completed')));
		create index idx_orders_pending_expires on orders (expires_at, id) where status = 'pending_payment';
		create table payments (id bigserial primary key, status varchar not null constraint payments_status_check check (status in ('pending', 'paid', 'failed')));
		insert into users select 1;
		insert into vouchers (seller_id) values (null), (1);
		insert into orders (voucher_id, total, discount_amount, status) values (1, 90, 10, 'paid'), (2, 90, 10, 'shipped'), (null, 100, 0, 'completed')`))

	require.NoError(t, apply(up))
	require.Equal(t, []string{"1 100 3", "2 90 7", "3 100 -365"}, rows("select concat_ws(' ', id, seller_amount, round(extract(epoch from expires_at - now()) / 86400)) from orders order by id"))
	require.NoError(t, apply("insert into refunds (order_id, user_id, amount, reason) values (1, 1, 90, 'not_shipped'); insert into payments (status) values ('refunded')"))
	require.Error(t, apply("insert into refunds (order_id, user_id, amount, reason) values (1, 1, 90, 'returned')"), "one refund per order")
	require.ErrorContains(t, apply(down), "refunds or returns")
	require.NoError(t, apply("delete from refunds"))
	require.NoError(t, apply(down))
	require.Equal(t, []string{"failed"}, rows("select status from payments"))
	require.NoError(t, apply(up))
}
