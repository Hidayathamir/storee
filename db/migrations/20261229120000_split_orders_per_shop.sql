-- +migrate Up
-- One checkout is one payment. It holds one order per shop.
create table checkouts
(
    id         bigserial   primary key,
    user_id    bigint      not null references users (id) on delete cascade,
    total      bigint      not null default 0 check (total >= 0),
    created_at timestamptz not null default now(),
    updated_at timestamptz not null default now()
);
create index idx_checkouts_user_id on checkouts (user_id);

-- Every old order becomes its own checkout with the same id.
insert into checkouts (id, user_id, total, created_at, updated_at)
select id, user_id, total, created_at, updated_at from orders;
select setval(pg_get_serial_sequence('checkouts', 'id'), coalesce(max(id), 0) + 1, false) from checkouts;

-- A null seller_id means that the order has no seller, or that it is an old order with items of several shops.
alter table orders
    add column checkout_id bigint null references checkouts (id) on delete cascade,
    add column seller_id bigint null references users (id) on delete restrict;
update orders o
set checkout_id = o.id,
    seller_id = (select min(i.seller_id) from order_items i where i.order_id = o.id
                 having count(distinct coalesce(i.seller_id, 0)) = 1);
alter table orders alter column checkout_id set not null;
create index idx_orders_checkout_id on orders (checkout_id);

alter table payments
    add column checkout_id bigint null references checkouts (id) on delete cascade;
update payments set checkout_id = order_id;
alter table payments alter column checkout_id set not null;
create unique index idx_payments_checkout_id_unique on payments (checkout_id);
alter table payments drop column order_id;

-- +migrate Down
alter table payments
    add column order_id bigint null references orders (id) on delete cascade;
update payments p set order_id = (select min(o.id) from orders o where o.checkout_id = p.checkout_id);
alter table payments alter column order_id set not null;
create unique index idx_payments_order_id_unique on payments (order_id);
alter table payments drop column checkout_id;
drop index idx_orders_checkout_id;
alter table orders drop column seller_id, drop column checkout_id;
drop table checkouts;
