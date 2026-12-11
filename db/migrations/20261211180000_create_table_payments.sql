-- +migrate Up
create table payments
(
    id         bigserial   primary key,
    order_id   bigint      not null references orders (id) on delete cascade,
    user_id    bigint      not null references users (id) on delete cascade,
    method     varchar     not null default 'mock_card',
    status     varchar     not null default 'pending'
        check (status in ('pending', 'paid', 'failed')),
    amount     bigint      not null default 0 check (amount >= 0),
    token      varchar     not null,
    paid_at    timestamptz null,
    created_at timestamptz not null default now(),
    updated_at timestamptz not null default now()
);
create index idx_payments_user_id on payments (user_id);
create unique index idx_payments_order_id_unique on payments (order_id);
create unique index idx_payments_token on payments (token);
-- +migrate Down
drop table payments;
