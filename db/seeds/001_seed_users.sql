-- +migrate Up
-- Semua akun seed memakai password yang sama: password1234 (hash bcrypt di bawah).
insert into users (username, password, name, email, email_verified_at, avatar_url, bio)
values ('rizky_pratama', '$2b$10$xob6seN/wqE0ZqTH6cCK6.OTHAP1Yf9ZzaJTYiYqSmpPHd.g8sDPi', 'Rizky Pratama', 'rizky.pratama@gmail.com', now(), 'https://randomuser.me/api/portraits/men/32.jpg', 'Seller elektronik di Jakarta sejak 2021. Garansi resmi, kirim di hari yang sama.'),
       ('siti_rahma', '$2b$10$xob6seN/wqE0ZqTH6cCK6.OTHAP1Yf9ZzaJTYiYqSmpPHd.g8sDPi', 'Siti Rahma', 'siti.rahma@gmail.com', now(), 'https://randomuser.me/api/portraits/women/44.jpg', 'Jual alat tulis dan jurnal di Bandung. Packing aman, bisa COD.'),
       ('andi_wijaya', '$2b$10$xob6seN/wqE0ZqTH6cCK6.OTHAP1Yf9ZzaJTYiYqSmpPHd.g8sDPi', 'Andi Wijaya', 'andi.wijaya@gmail.com', now(), 'https://randomuser.me/api/portraits/men/75.jpg', 'Toko kebutuhan rumah dan fashion di Surabaya. Harga bersaing, stok selalu ada.'),
       ('budi_santoso', '$2b$10$xob6seN/wqE0ZqTH6cCK6.OTHAP1Yf9ZzaJTYiYqSmpPHd.g8sDPi', 'Budi Santoso', 'budi.santoso@gmail.com', now(), 'https://randomuser.me/api/portraits/men/41.jpg', 'Pembeli elektronik dan gadget.'),
       ('dewi_lestari', '$2b$10$xob6seN/wqE0ZqTH6cCK6.OTHAP1Yf9ZzaJTYiYqSmpPHd.g8sDPi', 'Dewi Lestari', 'dewi.lestari@gmail.com', now(), 'https://randomuser.me/api/portraits/women/68.jpg', 'Suka belanja peralatan dapur dan kebutuhan rumah.'),
       ('agus_prasetyo', '$2b$10$xob6seN/wqE0ZqTH6cCK6.OTHAP1Yf9ZzaJTYiYqSmpPHd.g8sDPi', 'Agus Prasetyo', 'agus.prasetyo@gmail.com', now(), 'https://randomuser.me/api/portraits/men/22.jpg', 'Koleksi keyboard mekanis dan gear meja kerja.'),
       ('rina_marlina', '$2b$10$xob6seN/wqE0ZqTH6cCK6.OTHAP1Yf9ZzaJTYiYqSmpPHd.g8sDPi', 'Rina Marlina', 'rina.marlina@gmail.com', now(), 'https://randomuser.me/api/portraits/women/65.jpg', 'Mahasiswa di Medan, cari alat tulis yang lucu dan terjangkau.'),
       ('joko_susilo', '$2b$10$xob6seN/wqE0ZqTH6cCK6.OTHAP1Yf9ZzaJTYiYqSmpPHd.g8sDPi', 'Joko Susilo', 'joko.susilo@gmail.com', now(), 'https://randomuser.me/api/portraits/men/52.jpg', 'Pembeli setia sejak 2023.'),
       ('maya_putri', '$2b$10$xob6seN/wqE0ZqTH6cCK6.OTHAP1Yf9ZzaJTYiYqSmpPHd.g8sDPi', 'Maya Putri', 'maya.putri@gmail.com', now(), 'https://randomuser.me/api/portraits/women/17.jpg', 'Suka fashion dan tas untuk kuliah.'),
       ('fajar_ramadhan', '$2b$10$xob6seN/wqE0ZqTH6cCK6.OTHAP1Yf9ZzaJTYiYqSmpPHd.g8sDPi', 'Fajar Ramadhan', 'fajar.ramadhan@gmail.com', now(), 'https://randomuser.me/api/portraits/men/85.jpg', 'Baru mulai belanja online di sini.')
on conflict do nothing;

-- Reset password pada seed ulang agar login yang dikenal selalu pulih.
update users
set password = '$2b$10$xob6seN/wqE0ZqTH6cCK6.OTHAP1Yf9ZzaJTYiYqSmpPHd.g8sDPi',
    email_verified_at = coalesce(email_verified_at, now())
where username in ('rizky_pratama', 'siti_rahma', 'andi_wijaya', 'budi_santoso', 'dewi_lestari',
                   'agus_prasetyo', 'rina_marlina', 'joko_susilo', 'maya_putri', 'fajar_ramadhan');

-- Admin platform untuk kategori, voucher platform, dan flash sale platform.
insert into users (username, password, name, email, email_verified_at, avatar_url, bio, is_admin)
values ('admin_storee', '$2b$10$xob6seN/wqE0ZqTH6cCK6.OTHAP1Yf9ZzaJTYiYqSmpPHd.g8sDPi', 'Admin Storee', 'admin.storee@example.com', now(), '', 'Admin platform.', true)
on conflict do nothing;
update users
set password = '$2b$10$xob6seN/wqE0ZqTH6cCK6.OTHAP1Yf9ZzaJTYiYqSmpPHd.g8sDPi', is_admin = true
where username = 'admin_storee';

-- +migrate Down
delete from users where username = 'admin_storee';
delete from users
where username in ('rizky_pratama', 'siti_rahma', 'andi_wijaya', 'budi_santoso', 'dewi_lestari',
                   'agus_prasetyo', 'rina_marlina', 'joko_susilo', 'maya_putri', 'fajar_ramadhan');
