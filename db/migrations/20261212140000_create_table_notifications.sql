-- +migrate Up
create table notifications
(
    id         bigserial   primary key,
    user_id    bigint      not null references users (id) on delete cascade,
    order_id   bigint      not null references orders (id) on delete cascade,
    type       varchar(50) not null,
    title      varchar(200) not null,
    message    text        not null,
    read_at    timestamptz,
    created_at timestamptz not null default now(),
    updated_at timestamptz not null default now(),
    unique (user_id, order_id, type)
);
create index idx_notifications_user_created
    on notifications (user_id, created_at desc, id desc);
create index idx_notifications_user_unread
    on notifications (user_id, read_at)
    where read_at is null;
-- +migrate Down
drop table notifications;
