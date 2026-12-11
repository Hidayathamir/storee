-- +migrate Up
create table product_variants
(
    id         bigserial   primary key,
    product_id bigint      not null references products (id) on delete cascade,
    sku        varchar     not null,
    price      bigint      not null default 0 check (price >= 0),
    stock      bigint      not null default 0 check (stock >= 0),
    created_at timestamptz not null default now(),
    updated_at timestamptz not null default now(),
    deleted_at timestamptz null
);

create index idx_product_variants_product_id on product_variants (product_id);
create index idx_product_variants_deleted_at on product_variants (deleted_at);

create unique index idx_product_variants_sku_active
    on product_variants (sku) where deleted_at is null;

create table product_variant_options
(
    id           bigserial   primary key,
    variant_id   bigint      not null references product_variants (id) on delete cascade,
    option_name  varchar     not null,
    option_value varchar     not null,
    created_at   timestamptz not null default now(),
    updated_at   timestamptz not null default now()
);

create index idx_product_variant_options_variant_id on product_variant_options (variant_id);

create unique index idx_product_variant_options_variant_name
    on product_variant_options (variant_id, option_name);

-- +migrate Down
drop table product_variant_options;
drop table product_variants;
