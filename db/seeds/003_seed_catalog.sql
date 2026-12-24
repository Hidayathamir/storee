-- +migrate Up
-- Demo catalog for fresh E2E testing: categories, active products owned by
-- demo (most) and alice (two), each with a variant so listing shows a price.
-- Keyboard variant has a Color option so variant options render.
insert into categories (name, slug)
values ('Demo', 'demo'),
       ('Electronics', 'electronics')
on conflict do nothing;

insert into products (name, slug, description, category_id, status, seller_id)
select v.name, v.slug, v.description, c.id, 'active', (select id from users where username = v.seller)
from categories c,
     (values
         ('Demo Keyboard', 'demo-keyboard', 'Mechanical keyboard for everyday typing.', 'demo'),
         ('Demo Mouse', 'demo-mouse', 'Wireless mouse with silent clicks.', 'demo'),
         ('Demo Monitor', 'demo-monitor', '27-inch monitor for desk setups.', 'demo'),
         ('Demo Headphones', 'demo-headphones', 'Over-ear headphones for calls and music.', 'demo'),
         ('Demo Mug', 'demo-mug', 'Ceramic mug for hot drinks.', 'demo'),
         ('Demo Backpack', 'demo-backpack', 'Everyday carry backpack with laptop sleeve.', 'demo'),
         ('Alice Notebook', 'alice-notebook', 'Ruled notebook, 200 pages.', 'alice'),
         ('Alice Pen Set', 'alice-pen-set', 'Set of three gel pens.', 'alice')
     ) as v(name, slug, description, seller)
where c.slug = 'demo'
  and exists (select 1 from users where username = v.seller)
on conflict do nothing;

insert into product_variants (product_id, sku, price, stock)
select p.id, p.slug || '-std', v.price, 10
from products p
join (values
         ('demo-keyboard', 149000),
         ('demo-mouse', 89000),
         ('demo-monitor', 1299000),
         ('demo-headphones', 299000),
         ('demo-mug', 49000),
         ('demo-backpack', 349000),
         ('alice-notebook', 25000),
         ('alice-pen-set', 15000)
     ) as v(slug, price) on v.slug = p.slug
where p.deleted_at is null
on conflict do nothing;

insert into product_variant_options (variant_id, option_name, option_value)
select pv.id, 'Color', 'Black'
from product_variants pv
join products p on p.id = pv.product_id
where p.slug = 'demo-keyboard'
  and not exists (
      select 1 from product_variant_options o
      where o.variant_id = pv.id and o.option_name = 'Color' and o.option_value = 'Black'
  )
on conflict do nothing;

insert into product_variant_options (variant_id, option_name, option_value)
select pv.id, 'Color', 'White'
from product_variants pv
join products p on p.id = pv.product_id
where p.slug = 'demo-keyboard'
  and not exists (
      select 1 from product_variant_options o
      where o.variant_id = pv.id and o.option_name = 'Color' and o.option_value = 'White'
  )
on conflict do nothing;

-- +migrate Down
delete from product_variant_options where variant_id in (select id from product_variants where sku like 'demo-%-std' or sku like 'alice-%-std');
delete from product_variants where sku like 'demo-%-std' or sku like 'alice-%-std';
delete from products where slug like 'demo-%' or slug like 'alice-notebook' or slug like 'alice-pen-set';
delete from categories where slug in ('demo', 'electronics');
