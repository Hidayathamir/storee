-- +migrate Up
alter table products
    add column seller_id bigint null references users (id) on delete restrict;
create index idx_products_seller_id on products (seller_id);
alter table order_items
    add column seller_id bigint null references users (id) on delete restrict;
-- Backfill order items from their product seller; products without a known
-- seller (legacy rows) stay null until a seller claims them via re-save.
update order_items oi
set seller_id = p.seller_id
from products p
where oi.product_id = p.id
  and oi.seller_id is null
  and p.seller_id is not null;
create index idx_order_items_seller_id on order_items (seller_id);
-- +migrate Down
drop index idx_order_items_seller_id;
alter table order_items drop column seller_id;
drop index idx_products_seller_id;
alter table products drop column seller_id;
