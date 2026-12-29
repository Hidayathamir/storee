-- +migrate Up
-- An order written during the copy would point to a checkout that does not exist.
lock table orders, payments in access exclusive mode;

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
    add column seller_id bigint null references users (id) on delete restrict,
    add column delivery_address jsonb null;
update orders o
set checkout_id = o.id,
    seller_id = (select min(i.seller_id) from order_items i where i.order_id = o.id
                 having count(distinct coalesce(i.seller_id, 0)) = 1);
-- The order keeps a copy, so a later edit of the address does not change it.
update orders o
set delivery_address = jsonb_build_object('recipient_name', a.recipient_name, 'phone', a.phone, 'province', a.province, 'city', a.city, 'district', a.district, 'postal_code', a.postal_code, 'detail', a.detail)
from addresses a
where a.id = o.address_id;
alter table orders alter column checkout_id set not null;
create index idx_orders_checkout_id on orders (checkout_id);

alter table payments
    add column checkout_id bigint null references checkouts (id) on delete cascade;
update payments set checkout_id = order_id;
alter table payments alter column checkout_id set not null;
create unique index idx_payments_checkout_id_unique on payments (checkout_id);
alter table payments drop column order_id;

-- +migrate Down
-- One old payment covers one order, so a payment for several orders has no old form.
-- +migrate StatementBegin
do $$
begin
    if exists (select 1 from orders group by checkout_id having count(*) > 1) then
        raise exception 'cannot go back: a checkout has more than one order';
    end if;
end
$$;
-- +migrate StatementEnd
alter table payments
    add column order_id bigint null references orders (id) on delete cascade;
update payments p set order_id = (select min(o.id) from orders o where o.checkout_id = p.checkout_id);
alter table payments alter column order_id set not null;
create unique index idx_payments_order_id_unique on payments (order_id);
alter table payments drop column checkout_id;
drop index idx_orders_checkout_id;
alter table orders drop column delivery_address, drop column seller_id, drop column checkout_id;
drop table checkouts;
