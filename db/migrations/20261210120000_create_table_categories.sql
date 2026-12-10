-- +migrate Up
create table categories
(
    id         bigserial   primary key,
    name       varchar     not null,
    slug       varchar     not null,
    parent_id  bigint      null references categories (id) on delete restrict,
    created_at timestamptz not null default now(),
    updated_at timestamptz not null default now(),
    deleted_at timestamptz null
);

create index idx_categories_parent_id on categories (parent_id);

create index idx_categories_deleted_at on categories (deleted_at);

create unique index idx_categories_slug_active
    on categories (slug) where deleted_at is null;

-- +migrate Down
drop table categories;
