-- +migrate Up
-- A notification is about an order or about a product.
alter table notifications
    alter column order_id drop not null,
    add column product_id bigint references products (id) on delete cascade;
create index idx_notifications_product on notifications (product_id) where product_id is not null;

-- +migrate Down
delete from notifications where order_id is null;
alter table notifications
    drop column product_id,
    alter column order_id set not null;
