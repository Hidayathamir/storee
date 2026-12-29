-- +migrate Up
insert into wishlist_items (user_id, product_id)
select u.id, p.id
from users u
join products p on true
join (values
    ('budi_santoso', 'keyboard-mekanik-rgb-75'),
    ('budi_santoso', 'monitor-27-inci-qhd'),
    ('dewi_lestari', 'mug-keramik-350ml'),
    ('rina_marlina', 'tas-ransel-laptop-14'),
    ('maya_putri', 'headphone-bluetooth-anc'),
    ('agus_prasetyo', 'keyboard-mekanik-rgb-75')
) as v(username, slug) on v.username = u.username and v.slug = p.slug
where not exists (
    select 1 from wishlist_items w
    where w.user_id = u.id and w.product_id = p.id
)
on conflict do nothing;

insert into seller_follows (follower_id, following_id)
select follower.id, following.id
from users follower
join users following on true
join (values
    ('budi_santoso', 'rizky_pratama'),
    ('dewi_lestari', 'andi_wijaya'),
    ('rina_marlina', 'siti_rahma'),
    ('maya_putri', 'andi_wijaya'),
    ('agus_prasetyo', 'rizky_pratama'),
    ('joko_susilo', 'rizky_pratama'),
    ('fajar_ramadhan', 'siti_rahma')
) as v(follower, following_username) on v.follower = follower.username and v.following_username = following.username
where not exists (
    select 1 from seller_follows f
    where f.follower_id = follower.id and f.following_id = following.id
)
on conflict do nothing;

with c as (
    insert into checkouts (user_id, total, created_at, updated_at)
    select u.id, 674100, now() - interval '3 days', now() - interval '3 days'
    from users u
    where u.username = 'budi_santoso'
      and not exists (select 1 from payments p where p.token = 'seed-pay-budi-keyboard')
    returning id, user_id
)
insert into orders (checkout_id, user_id, address_id, status, total, seller_amount, subtotal, voucher_id, voucher_code, discount_amount, expires_at, created_at, updated_at)
select c.id, u.id, a.id, 'completed', 674100, 749000, 749000, v.id, 'HEMAT10', 74900,
       now() - interval '3 days' + interval '30 minutes', now() - interval '3 days', now() - interval '3 days'
from users u
join c on c.user_id = u.id
join addresses a on a.user_id = u.id and a.is_default and a.deleted_at is null
left join vouchers v on v.code = 'HEMAT10' and v.deleted_at is null
where u.username = 'budi_santoso'
  and not exists (select 1 from payments p where p.token = 'seed-pay-budi-keyboard');

with c as (
    insert into checkouts (user_id, total, created_at, updated_at)
    select u.id, 158000, now() - interval '10 days', now() - interval '10 days'
    from users u
    where u.username = 'dewi_lestari'
      and not exists (select 1 from payments p where p.token = 'seed-pay-dewi-mug')
    returning id, user_id
)
insert into orders (checkout_id, user_id, address_id, status, total, seller_amount, subtotal, voucher_code, discount_amount, expires_at, created_at, updated_at)
select c.id, u.id, a.id, 'completed', 158000, 158000, 158000, '', 0,
       now() - interval '10 days' + interval '30 minutes', now() - interval '10 days', now() - interval '10 days'
from users u
join c on c.user_id = u.id
join addresses a on a.user_id = u.id and a.is_default and a.deleted_at is null
where u.username = 'dewi_lestari'
  and not exists (select 1 from payments p where p.token = 'seed-pay-dewi-mug');

with c as (
    insert into checkouts (user_id, total, created_at, updated_at)
    select u.id, 150000, now() - interval '7 days', now() - interval '7 days'
    from users u
    where u.username = 'rina_marlina'
      and not exists (select 1 from payments p where p.token = 'seed-pay-rina-notebook')
    returning id, user_id
)
insert into orders (checkout_id, user_id, address_id, status, total, seller_amount, subtotal, voucher_id, voucher_code, discount_amount, expires_at, created_at, updated_at)
select c.id, u.id, a.id, 'completed', 150000, 155000, 155000, v.id, 'POTONG5RB', 5000,
       now() - interval '7 days' + interval '30 minutes', now() - interval '7 days', now() - interval '7 days'
from users u
join c on c.user_id = u.id
join addresses a on a.user_id = u.id and a.is_default and a.deleted_at is null
left join vouchers v on v.code = 'POTONG5RB' and v.deleted_at is null
where u.username = 'rina_marlina'
  and not exists (select 1 from payments p where p.token = 'seed-pay-rina-notebook');

insert into payments (checkout_id, user_id, method, status, amount, token, paid_at, created_at, updated_at)
select o.checkout_id, o.user_id, 'mock_card', 'paid', o.total, t.token, o.created_at + interval '5 minutes', o.created_at, o.created_at
from orders o
join users u on u.id = o.user_id
join (values ('budi_santoso', 'seed-pay-budi-keyboard')) as t(username, token) on t.username = u.username
where not exists (select 1 from payments p where p.token = t.token);

insert into payments (checkout_id, user_id, method, status, amount, token, paid_at, created_at, updated_at)
select o.checkout_id, o.user_id, 'mock_card', 'paid', o.total, t.token, o.created_at + interval '5 minutes', o.created_at, o.created_at
from orders o
join users u on u.id = o.user_id
join (values ('dewi_lestari', 'seed-pay-dewi-mug')) as t(username, token) on t.username = u.username
where not exists (select 1 from payments p where p.token = t.token);

insert into payments (checkout_id, user_id, method, status, amount, token, paid_at, created_at, updated_at)
select o.checkout_id, o.user_id, 'mock_card', 'paid', o.total, t.token, o.created_at + interval '5 minutes', o.created_at, o.created_at
from orders o
join users u on u.id = o.user_id
join (values ('rina_marlina', 'seed-pay-rina-notebook')) as t(username, token) on t.username = u.username
where not exists (select 1 from payments p where p.token = t.token);

insert into order_items (order_id, seller_id, variant_id, product_id, product_name, image_url, variant_sku, unit_price, quantity, regular_quantity, flash_quantity)
select o.id, p.seller_id, pv.id, p.id, p.name, pi.image_url, pv.sku, v.unit_price, v.quantity, v.quantity, 0
from orders o
join users u on u.id = o.user_id and u.username = 'budi_santoso'
join (values ('keyboard-mekanik-rgb-75', 749000::bigint, 1::bigint)) as v(slug, unit_price, quantity) on true
join products p on p.slug = v.slug
join product_variants pv on pv.product_id = p.id
join product_images pi on pi.product_id = p.id
where exists (select 1 from payments pay where pay.checkout_id = o.checkout_id and pay.token = 'seed-pay-budi-keyboard')
  and not exists (select 1 from order_items oi where oi.order_id = o.id and oi.variant_sku = pv.sku)
on conflict do nothing;

insert into order_items (order_id, seller_id, variant_id, product_id, product_name, image_url, variant_sku, unit_price, quantity, regular_quantity, flash_quantity)
select o.id, p.seller_id, pv.id, p.id, p.name, pi.image_url, pv.sku, v.unit_price, v.quantity, v.quantity, 0
from orders o
join users u on u.id = o.user_id and u.username = 'dewi_lestari'
join (values ('mug-keramik-350ml', 79000::bigint, 2::bigint)) as v(slug, unit_price, quantity) on true
join products p on p.slug = v.slug
join product_variants pv on pv.product_id = p.id
join product_images pi on pi.product_id = p.id
where exists (select 1 from payments pay where pay.checkout_id = o.checkout_id and pay.token = 'seed-pay-dewi-mug')
  and not exists (select 1 from order_items oi where oi.order_id = o.id and oi.variant_sku = pv.sku)
on conflict do nothing;

insert into order_items (order_id, seller_id, variant_id, product_id, product_name, image_url, variant_sku, unit_price, quantity, regular_quantity, flash_quantity)
select o.id, p.seller_id, pv.id, p.id, p.name, pi.image_url, pv.sku, v.unit_price, v.quantity, v.quantity, 0
from orders o
join users u on u.id = o.user_id and u.username = 'rina_marlina'
join (values
    ('buku-catatan-grid-a5', 65000::bigint, 1::bigint),
    ('pulpen-gel-set-isi-3', 45000::bigint, 2::bigint)
) as v(slug, unit_price, quantity) on true
join products p on p.slug = v.slug
join product_variants pv on pv.product_id = p.id
join product_images pi on pi.product_id = p.id
where exists (select 1 from payments pay where pay.checkout_id = o.checkout_id and pay.token = 'seed-pay-rina-notebook')
  and not exists (select 1 from order_items oi where oi.order_id = o.id and oi.variant_sku = pv.sku)
on conflict do nothing;

update orders o
set seller_id = (select min(i.seller_id) from order_items i where i.order_id = o.id
                 having count(distinct coalesce(i.seller_id, 0)) = 1)
where o.seller_id is null;

update orders o
set delivery_address = jsonb_build_object('recipient_name', a.recipient_name, 'phone', a.phone, 'province', a.province, 'city', a.city, 'district', a.district, 'postal_code', a.postal_code, 'detail', a.detail)
from addresses a
where a.id = o.address_id and o.delivery_address is null;

insert into shipments (order_id, courier, service, tracking_number, status, shipped_at, delivered_at, created_at, updated_at)
select o.id, 'jne', 'REG', t.tracking, 'delivered', o.created_at + interval '1 day', o.created_at + interval '3 days', o.created_at + interval '1 day', o.created_at + interval '3 days'
from orders o
join users u on u.id = o.user_id
join (values ('budi_santoso', 'seed-pay-budi-keyboard', 'JNE-SEED-001')) as t(username, token, tracking) on t.username = u.username
where exists (select 1 from payments pay where pay.checkout_id = o.checkout_id and pay.token = t.token)
  and not exists (select 1 from shipments s where s.tracking_number = t.tracking);

insert into shipments (order_id, courier, service, tracking_number, status, shipped_at, delivered_at, created_at, updated_at)
select o.id, 'jne', 'REG', t.tracking, 'delivered', o.created_at + interval '1 day', o.created_at + interval '3 days', o.created_at + interval '1 day', o.created_at + interval '3 days'
from orders o
join users u on u.id = o.user_id
join (values ('dewi_lestari', 'seed-pay-dewi-mug', 'JNE-SEED-002')) as t(username, token, tracking) on t.username = u.username
where exists (select 1 from payments pay where pay.checkout_id = o.checkout_id and pay.token = t.token)
  and not exists (select 1 from shipments s where s.tracking_number = t.tracking);

insert into shipments (order_id, courier, service, tracking_number, status, shipped_at, delivered_at, created_at, updated_at)
select o.id, 'sicepat', 'BEST', t.tracking, 'delivered', o.created_at + interval '1 day', o.created_at + interval '2 days', o.created_at + interval '1 day', o.created_at + interval '2 days'
from orders o
join users u on u.id = o.user_id
join (values ('rina_marlina', 'seed-pay-rina-notebook', 'SIC-SEED-003')) as t(username, token, tracking) on t.username = u.username
where exists (select 1 from payments pay where pay.checkout_id = o.checkout_id and pay.token = t.token)
  and not exists (select 1 from shipments s where s.tracking_number = t.tracking);

insert into product_reviews (product_id, user_id, rating, review_text)
select p.id, u.id, v.rating, v.review_text
from users u
join products p on true
join (values
    ('budi_santoso', 'keyboard-mekanik-rgb-75', 5, 'Keyboard enak dipakai, switch halus dan RGB tidak norak. Pengiriman juga cepat.'),
    ('dewi_lestari', 'mug-keramik-350ml', 5, 'Mug bagus, tidak mudah retak, dan sesuai foto. Recommended.'),
    ('rina_marlina', 'buku-catatan-grid-a5', 4, 'Kertas tebal dan gridnya rapi. Sampul agak mudah lecet, selebihnya bagus.')
) as v(username, slug, rating, review_text) on v.username = u.username and v.slug = p.slug
where not exists (
    select 1 from product_reviews r
    where r.product_id = p.id and r.user_id = u.id
)
on conflict do nothing;

update products set sold_count = sold.quantity
from (
    select order_items.product_id, sum(order_items.quantity) as quantity
    from order_items
    join orders on orders.id = order_items.order_id
    where orders.status = 'completed'
    group by order_items.product_id
) sold
where sold.product_id = products.id;

-- +migrate Down
delete from product_reviews where user_id in (select id from users where username in ('budi_santoso', 'dewi_lestari', 'rina_marlina'));
delete from shipments where tracking_number in ('JNE-SEED-001', 'JNE-SEED-002', 'SIC-SEED-003');
delete from checkouts where id in (select checkout_id from payments where token in ('seed-pay-budi-keyboard', 'seed-pay-dewi-mug', 'seed-pay-rina-notebook'));
delete from wishlist_items where user_id in (select id from users where username in ('budi_santoso', 'dewi_lestari', 'rina_marlina', 'maya_putri', 'agus_prasetyo'));
delete from seller_follows where follower_id in (select id from users where username in ('budi_santoso', 'dewi_lestari', 'rina_marlina', 'maya_putri', 'agus_prasetyo', 'joko_susilo', 'fajar_ramadhan'));
