-- +migrate Up
create table shipments
(
    id              bigserial   primary key,
    order_id        bigint      not null references orders (id) on delete cascade,
    courier         varchar     not null,
    service         varchar     not null default '',
    tracking_number varchar     not null,
    status          varchar     not null default 'preparing'
        check (status in ('preparing', 'shipped', 'delivered')),
    shipped_at      timestamptz null,
    delivered_at    timestamptz null,
    created_at      timestamptz not null default now(),
    updated_at      timestamptz not null default now()
);
create unique index idx_shipments_order_id_unique on shipments (order_id);

-- +migrate Down
drop table shipments;
