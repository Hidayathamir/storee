-- +migrate Up
create table product_reviews
(
    id          bigserial   primary key,
    product_id  bigint      not null references products (id) on delete cascade,
    user_id     bigint      not null references users (id) on delete cascade,
    rating      integer     not null check (rating between 1 and 5),
    review_text varchar     not null default '',
    created_at  timestamptz not null default now(),
    updated_at  timestamptz not null default now()
);
create unique index idx_product_reviews_product_user_unique
    on product_reviews (product_id, user_id);
create index idx_product_reviews_product_created
    on product_reviews (product_id, created_at desc, id desc);
create index idx_product_reviews_user_id on product_reviews (user_id);
-- +migrate Down
drop table product_reviews;
