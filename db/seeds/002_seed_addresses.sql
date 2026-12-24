-- +migrate Up
-- Checkout needs an address. Alice gets a default (home) + office address.
-- Demo seller gets a default address so seller-side flows work too.
insert into addresses (user_id, recipient_name, phone, label, province, city, district, postal_code, detail, is_default)
select id, 'Alice', '081234567890', 'home', 'DKI Jakarta', 'Jakarta Selatan', 'Kebayoran Baru', '12180', 'Jl. Sudirman No. 1', true
from users
where username = 'alice'
  and not exists (
      select 1 from addresses
      where user_id = users.id and detail = 'Jl. Sudirman No. 1'
  )
on conflict do nothing;

insert into addresses (user_id, recipient_name, phone, label, province, city, district, postal_code, detail, is_default)
select id, 'Alice', '081200000000', 'office', 'Jawa Barat', 'Bandung', 'Coblong', '40132', 'Jl. Dago No. 2', false
from users
where username = 'alice'
  and not exists (
      select 1 from addresses
      where user_id = users.id and detail = 'Jl. Dago No. 2'
  )
on conflict do nothing;

insert into addresses (user_id, recipient_name, phone, label, province, city, district, postal_code, detail, is_default)
select id, 'Demo Seller', '081234567890', 'home', 'DKI Jakarta', 'Jakarta Selatan', 'Kebayoran Baru', '12180', 'Jl. Sudirman No. 1', true
from users
where username = 'demo'
  and not exists (
      select 1 from addresses
      where user_id = users.id and detail = 'Jl. Sudirman No. 1'
  )
on conflict do nothing;

-- +migrate Down
delete from addresses where user_id in (select id from users where username in ('alice', 'demo'));
