-- +migrate Up
create table orders
(
    id         bigserial   primary key,
    user_id    bigint      not null references users (id) on delete cascade,
    address_id bigint      not null references addresses (id) on delete restrict,
    status     varchar     not null default 'pending_payment'
        check (status in ('pending_payment', 'paid', 'cancelled')),
    total      bigint      not null default 0 check (total >= 0),
    created_at timestamptz not null default now(),
    updated_at timestamptz not null default now()
);
create index idx_orders_user_id on orders (user_id);
create index idx_orders_user_created on orders (user_id, created_at desc, id desc);
create table order_items
(
    id           bigserial   primary key,
    order_id     bigint      not null references orders (id) on delete cascade,
    variant_id   bigint      not null references product_variants (id) on delete restrict,
    product_id   bigint      not null references products (id) on delete restrict,
    product_name varchar     not null,
    variant_sku  varchar     not null,
    unit_price   bigint      not null default 0 check (unit_price >= 0),
    quantity     bigint      not null default 1 check (quantity >= 1),
    created_at   timestamptz not null default now(),
    updated_at   timestamptz not null default now()
);
create index idx_order_items_order_id on order_items (order_id);
create table order_item_options
(
    id            bigserial   primary key,
    order_item_id bigint      not null references order_items (id) on delete cascade,
    option_name   varchar     not null,
    option_value  varchar     not null,
    created_at    timestamptz not null default now(),
    updated_at    timestamptz not null default now()
);
create index idx_order_item_options_order_item_id on order_item_options (order_item_id);
create unique index idx_order_item_options_item_name
    on order_item_options (order_item_id, option_name);
-- +migrate Down
drop table order_item_options;
drop table order_items;
drop table orders;
