-- +migrate Up
insert into categories (name, slug)
values ('Elektronik', 'elektronik'),
       ('Rumah & Dapur', 'rumah-dan-dapur'),
       ('Fashion', 'fashion'),
       ('Alat Tulis', 'alat-tulis')
on conflict do nothing;

insert into products (name, slug, description, category_id, status, weight_grams, seller_id)
select v.name, v.slug, v.description, c.id, 'active', v.weight_grams, (select id from users where username = v.seller)
from categories c,
     (values
         ('Keyboard Mekanik RGB 75%', 'keyboard-mekanik-rgb-75', 'Keyboard mekanik 75% dengan switch hot-swap, keycap PBT, dan lampu RGB untuk kerja dan gaming.', 'elektronik', 'rizky_pratama', 1200),
         ('Mouse Wireless Senyap', 'mouse-wireless-senyap', 'Mouse wireless dengan klik senyap dan baterai tahan lama sampai 18 bulan.', 'elektronik', 'rizky_pratama', 200),
         ('Monitor 27 Inci QHD', 'monitor-27-inci-qhd', 'Monitor IPS 27 inci resolusi QHD dengan refresh rate 165 Hz, cocok untuk kerja dan gaming.', 'elektronik', 'rizky_pratama', 6500),
         ('Headphone Bluetooth ANC', 'headphone-bluetooth-anc', 'Headphone over-ear dengan noise cancelling aktif dan baterai sampai 40 jam.', 'elektronik', 'rizky_pratama', 500),
         ('Mug Keramik 350ml', 'mug-keramik-350ml', 'Mug keramik 350ml dengan lapisan mengkilap, aman untuk microwave dan dishwasher.', 'rumah-dan-dapur', 'andi_wijaya', 400),
         ('Tas Ransel Laptop 14 Inci', 'tas-ransel-laptop-14', 'Ransel harian dengan slot laptop 14 inci, kantong anti air, dan port USB eksternal.', 'fashion', 'andi_wijaya', 900),
         ('Buku Catatan Grid A5', 'buku-catatan-grid-a5', 'Buku catatan grid A5, 200 halaman kertas 80gsm, sampul hardcover.', 'alat-tulis', 'siti_rahma', 350),
         ('Pulpen Gel Set Isi 3', 'pulpen-gel-set-isi-3', 'Set tiga pulpen gel 0.5mm warna hitam, biru, dan merah dengan tinta cepat kering.', 'alat-tulis', 'siti_rahma', 100)
     ) as v(name, slug, description, category_slug, seller, weight_grams)
where c.slug = v.category_slug
  and exists (select 1 from users where username = v.seller)
on conflict do nothing;

insert into product_images (product_id, image_url, position)
select p.id, v.image_url, 0
from products p
join (values
         ('keyboard-mekanik-rgb-75', 'https://images.unsplash.com/photo-1587829741301-dc798b83add3?w=800&q=80&auto=format&fit=crop'),
         ('mouse-wireless-senyap', 'https://images.unsplash.com/photo-1527864550417-7fd91fc51a46?w=800&q=80&auto=format&fit=crop'),
         ('monitor-27-inci-qhd', 'https://images.unsplash.com/photo-1527443224154-c4a3942d3acf?w=800&q=80&auto=format&fit=crop'),
         ('headphone-bluetooth-anc', 'https://images.unsplash.com/photo-1505740420928-5e560c06d30e?w=800&q=80&auto=format&fit=crop'),
         ('mug-keramik-350ml', 'https://images.unsplash.com/photo-1514228742587-6b1558fcca3d?w=800&q=80&auto=format&fit=crop'),
         ('tas-ransel-laptop-14', 'https://images.unsplash.com/photo-1553062407-98eeb64c6a62?w=800&q=80&auto=format&fit=crop'),
         ('buku-catatan-grid-a5', 'https://images.unsplash.com/photo-1531346878377-a5be20888e57?w=800&q=80&auto=format&fit=crop'),
         ('pulpen-gel-set-isi-3', 'https://images.unsplash.com/photo-1585336261022-680e295ce3fe?w=800&q=80&auto=format&fit=crop')
     ) as v(slug, image_url) on v.slug = p.slug
where p.deleted_at is null
  and not exists (
      select 1 from product_images pi
      where pi.product_id = p.id and pi.image_url = v.image_url
  )
on conflict do nothing;

insert into product_variants (product_id, sku, price, stock)
select p.id, v.sku, v.price, v.stock
from products p
join (values
         ('keyboard-mekanik-rgb-75', 'KB-RGB75-BLK', 749000, 25),
         ('mouse-wireless-senyap', 'MS-WL-SNT-01', 249000, 40),
         ('monitor-27-inci-qhd', 'MN-27QHD-IPS', 3499000, 12),
         ('headphone-bluetooth-anc', 'HP-BT-ANC01', 1299000, 30),
         ('mug-keramik-350ml', 'MG-KRM350-WHT', 79000, 100),
         ('tas-ransel-laptop-14', 'TS-RSL14-NVY', 459000, 35),
         ('buku-catatan-grid-a5', 'BC-GRD-A5-01', 65000, 80),
         ('pulpen-gel-set-isi-3', 'PG-GEL3-BLU', 45000, 150)
     ) as v(slug, sku, price, stock) on v.slug = p.slug
where p.deleted_at is null
on conflict do nothing;

insert into product_variant_options (variant_id, option_name, option_value)
select pv.id, 'Color', 'Black'
from product_variants pv
join products p on p.id = pv.product_id
where p.slug = 'keyboard-mekanik-rgb-75'
  and not exists (
      select 1 from product_variant_options o
      where o.variant_id = pv.id and o.option_name = 'Color'
  )
on conflict do nothing;

-- +migrate Down
delete from product_images where product_id in (select id from products where slug in ('keyboard-mekanik-rgb-75', 'mouse-wireless-senyap', 'monitor-27-inci-qhd', 'headphone-bluetooth-anc', 'mug-keramik-350ml', 'tas-ransel-laptop-14', 'buku-catatan-grid-a5', 'pulpen-gel-set-isi-3'));
delete from product_variant_options where variant_id in (select id from product_variants where sku in ('KB-RGB75-BLK', 'MS-WL-SNT-01', 'MN-27QHD-IPS', 'HP-BT-ANC01', 'MG-KRM350-WHT', 'TS-RSL14-NVY', 'BC-GRD-A5-01', 'PG-GEL3-BLU'));
delete from product_variants where sku in ('KB-RGB75-BLK', 'MS-WL-SNT-01', 'MN-27QHD-IPS', 'HP-BT-ANC01', 'MG-KRM350-WHT', 'TS-RSL14-NVY', 'BC-GRD-A5-01', 'PG-GEL3-BLU');
delete from products where slug in ('keyboard-mekanik-rgb-75', 'mouse-wireless-senyap', 'monitor-27-inci-qhd', 'headphone-bluetooth-anc', 'mug-keramik-350ml', 'tas-ransel-laptop-14', 'buku-catatan-grid-a5', 'pulpen-gel-set-isi-3');
delete from categories where slug in ('elektronik', 'rumah-dan-dapur', 'fashion', 'alat-tulis');
