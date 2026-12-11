-- +migrate Up
create table vouchers
(
    id             bigserial   primary key,
    code           varchar     not null,
    discount_type  varchar     not null check (discount_type in ('amount', 'percent')),
    discount_value bigint      not null check (discount_value > 0),
    min_spend      bigint      not null default 0 check (min_spend >= 0),
    usage_limit    bigint      not null default 0 check (usage_limit >= 0),
    used_count     bigint      not null default 0 check (used_count >= 0),
    expires_at     timestamptz not null,
    created_at     timestamptz not null default now(),
    updated_at     timestamptz not null default now(),
    deleted_at     timestamptz null,
    check (discount_type <> 'percent' or discount_value <= 100)
);
create unique index idx_vouchers_code_active
    on vouchers (code) where deleted_at is null;
create table flash_sales
(
    id         bigserial   primary key,
    name       varchar     not null,
    starts_at  timestamptz not null,
    ends_at    timestamptz not null,
    created_at timestamptz not null default now(),
    updated_at timestamptz not null default now(),
    deleted_at timestamptz null,
    check (ends_at > starts_at)
);
create table flash_sale_variants
(
    id           bigserial   primary key,
    flash_sale_id bigint     not null references flash_sales (id) on delete cascade,
    variant_id   bigint      not null references product_variants (id) on delete cascade,
    flash_price  bigint      not null check (flash_price >= 0),
    flash_stock  bigint      not null check (flash_stock >= 0),
    flash_used   bigint      not null default 0 check (flash_used >= 0),
    created_at   timestamptz not null default now(),
    updated_at   timestamptz not null default now(),
    unique (flash_sale_id, variant_id)
);
create index idx_flash_sale_variants_flash_sale_id on flash_sale_variants (flash_sale_id);
create index idx_flash_sale_variants_variant_id on flash_sale_variants (variant_id);
create index idx_flash_sales_starts_ends on flash_sales (starts_at, ends_at);
alter table orders
    add column subtotal bigint not null default 0 check (subtotal >= 0),
    add column voucher_id bigint null references vouchers (id) on delete restrict,
    add column voucher_code varchar not null default '',
    add column discount_amount bigint not null default 0 check (discount_amount >= 0);
update orders set subtotal = total;
alter table order_items
    add column flash_sale_price bigint null check (flash_sale_price >= 0),
    add column regular_quantity bigint not null default 0 check (regular_quantity >= 0),
    add column flash_quantity bigint not null default 0 check (flash_quantity >= 0);
-- +migrate Down
alter table order_items
    drop column flash_quantity,
    drop column regular_quantity,
    drop column flash_sale_price;
alter table orders
    drop column discount_amount,
    drop column voucher_code,
    drop column voucher_id,
    drop column subtotal;
drop table flash_sale_variants;
drop table flash_sales;
drop table vouchers;
