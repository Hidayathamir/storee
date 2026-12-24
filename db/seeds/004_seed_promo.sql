-- +migrate Up
-- Voucher for the checkout path (alice preview/order with voucher_code), and
-- a live flash sale on the keyboard variant so flash price/stock is visible.
-- Voucher expiry is relative so re-seeding never goes stale.
insert into vouchers (code, discount_type, discount_value, min_spend, usage_limit, used_count, expires_at)
values ('DEMO10', 'percent', 10, 0, 0, 0, now() + interval '1 year'),
       ('DEMO5000', 'amount', 5000, 50000, 0, 0, now() + interval '1 year')
on conflict do nothing;

insert into flash_sales (name, starts_at, ends_at)
select 'Demo Flash Sale', now() - interval '1 day', now() + interval '30 days'
where not exists (select 1 from flash_sales where name = 'Demo Flash Sale' and deleted_at is null);

insert into flash_sale_variants (flash_sale_id, variant_id, flash_price, flash_stock, flash_used)
select fs.id, pv.id, 99000, 5, 0
from flash_sales fs
join product_variants pv on pv.sku = 'demo-keyboard-std'
where fs.name = 'Demo Flash Sale' and fs.deleted_at is null
on conflict do nothing;

-- +migrate Down
delete from flash_sale_variants where flash_sale_id in (select id from flash_sales where name = 'Demo Flash Sale');
delete from flash_sales where name = 'Demo Flash Sale';
delete from vouchers where code in ('DEMO10', 'DEMO5000');
