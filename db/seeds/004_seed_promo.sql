-- +migrate Up
insert into vouchers (code, discount_type, discount_value, min_spend, usage_limit, used_count, expires_at)
values ('HEMAT10', 'percent', 10, 0, 0, 0, now() + interval '1 year'),
       ('POTONG5RB', 'amount', 5000, 50000, 0, 0, now() + interval '1 year')
on conflict do nothing;

insert into flash_sales (name, starts_at, ends_at)
select 'Flash Sale Payday', now() - interval '1 day', now() + interval '30 days'
where not exists (select 1 from flash_sales where name = 'Flash Sale Payday' and deleted_at is null);

update flash_sales set starts_at = now() - interval '1 day', ends_at = now() + interval '30 days'
where name = 'Flash Sale Payday' and deleted_at is null and ends_at < now();

update vouchers set expires_at = now() + interval '1 year'
where code in ('HEMAT10', 'POTONG5RB') and expires_at < now();

insert into flash_sale_variants (flash_sale_id, variant_id, flash_price, flash_stock, flash_used)
select fs.id, pv.id, 599000, 20, 0
from flash_sales fs
join product_variants pv on pv.sku = 'KB-RGB75-BLK'
where fs.name = 'Flash Sale Payday' and fs.deleted_at is null
on conflict do nothing;

-- +migrate Down
delete from flash_sale_variants where flash_sale_id in (select id from flash_sales where name = 'Flash Sale Payday');
delete from flash_sales where name = 'Flash Sale Payday';
delete from vouchers where code in ('HEMAT10', 'POTONG5RB');
