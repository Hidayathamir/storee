-- +migrate Up
create table addresses
(
    id             bigserial   primary key,
    user_id        bigint      not null references users (id) on delete cascade,
    recipient_name varchar     not null,
    phone          varchar     not null,
    label          varchar     not null default 'home',
    province       varchar     not null,
    city           varchar     not null,
    district       varchar     not null,
    postal_code    varchar     not null,
    detail         varchar     not null,
    is_default     boolean     not null default false,
    created_at     timestamptz not null default now(),
    updated_at     timestamptz not null default now(),
    deleted_at     timestamptz null
);

create index idx_addresses_user_id on addresses (user_id);

create unique index idx_addresses_one_default_per_user
    on addresses (user_id) where is_default and deleted_at is null;

-- +migrate Down
drop table addresses;
