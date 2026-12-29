-- +migrate Up
create table product_views
(
    user_id    bigint      not null references users (id) on delete cascade,
    product_id bigint      not null references products (id) on delete cascade,
    viewed_at  timestamptz not null default now(),
    primary key (user_id, product_id)
);
create index idx_product_views_user_viewed on product_views (user_id, viewed_at desc);
create index idx_product_views_product_id on product_views (product_id);

-- +migrate Down
drop table product_views;
