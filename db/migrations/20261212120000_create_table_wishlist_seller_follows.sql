-- +migrate Up
create table wishlist_items
(
    id         bigserial   primary key,
    user_id    bigint      not null references users (id) on delete cascade,
    product_id bigint      not null references products (id) on delete cascade,
    created_at timestamptz not null default now(),
    updated_at timestamptz not null default now(),
    unique (user_id, product_id)
);
create index idx_wishlist_items_user_created
    on wishlist_items (user_id, created_at desc, id desc);
create index idx_wishlist_items_product_id on wishlist_items (product_id);
create table seller_follows
(
    id           bigserial   primary key,
    follower_id  bigint      not null references users (id) on delete cascade,
    following_id bigint      not null references users (id) on delete cascade,
    created_at   timestamptz not null default now(),
    updated_at   timestamptz not null default now(),
    unique (follower_id, following_id),
    check (follower_id <> following_id)
);
create index idx_seller_follows_follower_created
    on seller_follows (follower_id, created_at desc, id desc);
create index idx_seller_follows_following_created
    on seller_follows (following_id, created_at desc, id desc);
-- +migrate Down
drop table seller_follows;
drop table wishlist_items;
