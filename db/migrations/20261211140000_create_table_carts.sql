-- +migrate Up
create table carts
(
    id         bigserial   primary key,
    user_id    bigint      not null references users (id) on delete cascade,
    created_at timestamptz not null default now(),
    updated_at timestamptz not null default now()
);
create unique index idx_carts_user_id on carts (user_id);
create table cart_items
(
    id         bigserial   primary key,
    cart_id    bigint      not null references carts (id) on delete cascade,
    variant_id bigint      not null references product_variants (id) on delete cascade,
    quantity   bigint      not null default 1 check (quantity >= 1),
    created_at timestamptz not null default now(),
    updated_at timestamptz not null default now(),
    deleted_at timestamptz null
);
create index idx_cart_items_cart_id on cart_items (cart_id);
create index idx_cart_items_variant_id on cart_items (variant_id);
create unique index idx_cart_items_cart_variant_active
    on cart_items (cart_id, variant_id) where deleted_at is null;
-- +migrate Down
drop table cart_items;
drop table carts;
