-- +migrate Up
alter table chats
    add column product_id bigint null references products (id) on delete set null;

-- +migrate Down
alter table chats
    drop column product_id;
