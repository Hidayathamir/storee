-- +migrate Up
alter table users
    add column is_admin boolean not null default false;

-- A null seller_id means that the platform owns the row, so only an admin can change it.
alter table vouchers
    add column seller_id bigint null references users (id) on delete restrict,
    add column per_user_limit bigint not null default 0 check (per_user_limit >= 0);
create index idx_vouchers_seller_id on vouchers (seller_id);

alter table flash_sales
    add column seller_id bigint null references users (id) on delete restrict;
create index idx_flash_sales_seller_id on flash_sales (seller_id);

create index idx_orders_voucher_id_user_id on orders (voucher_id, user_id) where voucher_id is not null;

-- +migrate Down
drop index idx_orders_voucher_id_user_id;
drop index idx_flash_sales_seller_id;
alter table flash_sales drop column seller_id;
drop index idx_vouchers_seller_id;
alter table vouchers drop column per_user_limit, drop column seller_id;
alter table users drop column is_admin;
