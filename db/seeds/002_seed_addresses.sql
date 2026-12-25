-- +migrate Up
insert into addresses (user_id, recipient_name, phone, label, province, city, district, postal_code, detail, is_default)
select u.id, v.recipient_name, v.phone, 'home', v.province, v.city, v.district, v.postal_code, v.detail, true
from users u
join (values
    ('rizky_pratama', 'Rizky Pratama', '081234567890', 'DKI Jakarta', 'Jakarta Selatan', 'Kebayoran Baru', '12180', 'Jl. Sudirman No. 1'),
    ('siti_rahma', 'Siti Rahma', '081298765432', 'Jawa Barat', 'Bandung', 'Coblong', '40132', 'Jl. Ir. H. Juanda No. 15'),
    ('andi_wijaya', 'Andi Wijaya', '081355566677', 'Jawa Timur', 'Surabaya', 'Gubeng', '60281', 'Jl. Manyar Kertoarjo No. 8'),
    ('budi_santoso', 'Budi Santoso', '081377788899', 'Jawa Tengah', 'Semarang', 'Tembalang', '50275', 'Jl. Prof. Soedarto No. 21'),
    ('dewi_lestari', 'Dewi Lestari', '081922233344', 'DI Yogyakarta', 'Yogyakarta', 'Depok', '55281', 'Jl. Affandi No. 42'),
    ('agus_prasetyo', 'Agus Prasetyo', '081588899900', 'Jawa Barat', 'Bekasi', 'Bekasi Timur', '17111', 'Jl. Ahmad Yani No. 5'),
    ('rina_marlina', 'Rina Marlina', '081211122233', 'Sumatera Utara', 'Medan', 'Medan Baru', '20154', 'Jl. Dr. Mansyur No. 10'),
    ('joko_susilo', 'Joko Susilo', '081344455566', 'Jawa Timur', 'Malang', 'Klojen', '65112', 'Jl. Ijen No. 3'),
    ('maya_putri', 'Maya Putri', '081677788899', 'DKI Jakarta', 'Jakarta Timur', 'Duren Sawit', '13440', 'Jl. Mayjen Sutoyo No. 19'),
    ('fajar_ramadhan', 'Fajar Ramadhan', '081255566677', 'Sulawesi Selatan', 'Makassar', 'Panakkukang', '90231', 'Jl. Boulevard No. 7')
) as v(username, recipient_name, phone, province, city, district, postal_code, detail) on v.username = u.username
where not exists (
    select 1 from addresses a
    where a.user_id = u.id and a.detail = v.detail
)
on conflict do nothing;

-- +migrate Down
delete from addresses
where user_id in (
    select id from users
    where username in ('rizky_pratama', 'siti_rahma', 'andi_wijaya', 'budi_santoso', 'dewi_lestari',
                       'agus_prasetyo', 'rina_marlina', 'joko_susilo', 'maya_putri', 'fajar_ramadhan')
);
