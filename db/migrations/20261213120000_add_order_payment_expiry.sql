-- +migrate Up
alter table orders
    add column expires_at timestamptz null;
-- Backfill every row: shipped/completed/cancelled orders also need a
-- non-null deadline before SET NOT NULL, even though only pending ones sweep.
update orders
set expires_at = created_at + interval '30 minutes'
where expires_at is null;
alter table orders
    alter column expires_at set not null;
create index idx_orders_pending_expires
    on orders (expires_at, id) where status = 'pending_payment';
-- Legacy items have flash_quantity but no link id (never persisted);
-- the nullable column marks them so cancel skips only the flash return.
alter table order_items
    add column flash_sale_variant_id bigint null references flash_sale_variants (id) on delete restrict;
-- +migrate Down
alter table order_items
    drop column flash_sale_variant_id;
drop index idx_orders_pending_expires;
alter table orders
    drop column expires_at;
