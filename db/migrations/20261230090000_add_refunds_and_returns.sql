-- +migrate Up
-- An order that changes state during the copy would keep an old deadline.
lock table orders, payments in access exclusive mode;

alter table orders drop constraint orders_status_check;
alter table orders add constraint orders_status_check
    check (status in ('pending_payment', 'paid', 'cancelled', 'shipped', 'completed', 'return_requested', 'return_disputed', 'refunded'));
alter table payments drop constraint payments_status_check;
alter table payments add constraint payments_status_check
    check (status in ('pending', 'paid', 'failed', 'refunded'));

-- What the seller gets for the order. The platform pays its own vouchers.
alter table orders add column seller_amount bigint not null default 0 check (seller_amount >= 0);
update orders o
set seller_amount = o.total + case
    when exists (select 1 from vouchers v where v.id = o.voucher_id and v.seller_id is not null) then 0
    else o.discount_amount end;
-- Without a default, an old server that still runs cannot save an order that pays the seller nothing.
alter table orders alter column seller_amount drop default;

-- expires_at is the deadline of the current state, so old open orders start with a full period.
update orders set expires_at = now() + interval '3 days' where status = 'paid';
update orders set expires_at = now() + interval '7 days' where status = 'shipped';
drop index idx_orders_pending_expires;
create index idx_orders_status_expires on orders (status, expires_at, id);
create index idx_orders_seller_id_status on orders (seller_id, status) where seller_id is not null;

create table refunds
(
    id         bigserial   primary key,
    order_id   bigint      not null unique references orders (id) on delete restrict,
    user_id    bigint      not null references users (id) on delete restrict,
    amount     bigint      not null check (amount > 0),
    reason     varchar(50) not null check (reason in ('late_payment', 'not_shipped', 'returned')),
    created_at timestamptz not null default now(),
    updated_at timestamptz not null default now()
);

create table order_returns
(
    id          bigserial   primary key,
    order_id    bigint      not null unique references orders (id) on delete cascade,
    reason      varchar(50) not null check (reason in ('not_received', 'damaged', 'wrong_item', 'not_as_described', 'other')),
    detail      text        not null default '',
    seller_note text        not null default '',
    decision    varchar(50) not null default '' check (decision in ('', 'approved', 'rejected', 'withdrawn')),
    created_at  timestamptz not null default now(),
    updated_at  timestamptz not null default now()
);

-- +migrate Down
-- The old form has no place for a refund or a return, so going back would lose money records.
-- +migrate StatementBegin
do $$
begin
    if exists (select 1 from refunds) or exists (select 1 from order_returns) then
        raise exception 'cannot go back: there are refunds or returns';
    end if;
end
$$;
-- +migrate StatementEnd
drop table order_returns;
drop table refunds;
drop index idx_orders_seller_id_status;
drop index idx_orders_status_expires;
create index idx_orders_pending_expires
    on orders (expires_at, id) where status = 'pending_payment';
alter table orders drop column seller_amount;
update payments set status = 'failed' where status = 'refunded';
alter table payments drop constraint payments_status_check;
alter table payments add constraint payments_status_check
    check (status in ('pending', 'paid', 'failed'));
alter table orders drop constraint orders_status_check;
alter table orders add constraint orders_status_check
    check (status in ('pending_payment', 'paid', 'cancelled', 'shipped', 'completed'));
