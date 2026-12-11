-- +migrate Up
create table products
(
    id          bigserial   primary key,
    name        varchar     not null,
    slug        varchar     not null,
    description text        not null default '',
    category_id bigint      not null references categories (id) on delete restrict,
    status      varchar     not null default 'draft',
    created_at  timestamptz not null default now(),
    updated_at  timestamptz not null default now(),
    deleted_at  timestamptz null
);

create index idx_products_category_id on products (category_id);
create index idx_products_status on products (status);
create index idx_products_deleted_at on products (deleted_at);

create unique index idx_products_slug_active
    on products (slug) where deleted_at is null;

create table product_images
(
    id         bigserial   primary key,
    product_id bigint      not null references products (id) on delete cascade,
    image_url  text        not null,
    position   integer     not null default 0,
    created_at timestamptz not null default now(),
    updated_at timestamptz not null default now()
);

create index idx_product_images_product_id on product_images (product_id);

-- +migrate Down
drop table product_images;
drop table products;
