-- +migrate Up
-- A review has one reply of the seller. An empty reply means no reply.
alter table product_reviews
    add column seller_reply      varchar     not null default '',
    add column seller_replied_at timestamptz;

create table product_review_photos
(
    id         bigserial   primary key,
    review_id  bigint      not null references product_reviews (id) on delete cascade,
    photo_key  varchar     not null,
    created_at timestamptz not null default now()
);
create index idx_product_review_photos_review_id on product_review_photos (review_id, id);

-- +migrate Down
drop table product_review_photos;
alter table product_reviews
    drop column seller_replied_at,
    drop column seller_reply;
