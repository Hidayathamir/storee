-- +migrate Up
create table order_return_photos
(
    id         bigserial   primary key,
    order_id   bigint      not null references order_returns (order_id) on delete cascade,
    photo_key  varchar     not null,
    created_at timestamptz not null default now()
);
create index idx_order_return_photos_order_id on order_return_photos (order_id, id);

-- +migrate Down
drop table order_return_photos;
