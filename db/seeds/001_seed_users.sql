-- +migrate Up
-- All seeded users share password: password1234 (bcrypt below).
-- alice: buyer with addresses, also sells a few demo products.
-- bob: second buyer (reviews, orders, follows).
-- demo: main seller who owns most demo products.
insert into users (username, password, name, email, email_verified_at)
values ('alice', '$2b$10$xob6seN/wqE0ZqTH6cCK6.OTHAP1Yf9ZzaJTYiYqSmpPHd.g8sDPi', 'Alice', 'alice@example.com', now()),
       ('bob', '$2b$10$xob6seN/wqE0ZqTH6cCK6.OTHAP1Yf9ZzaJTYiYqSmpPHd.g8sDPi', 'Bob', 'bob@example.com', now()),
       ('demo', '$2b$10$xob6seN/wqE0ZqTH6cCK6.OTHAP1Yf9ZzaJTYiYqSmpPHd.g8sDPi', 'Demo Seller', 'demo@example.com', now())
on conflict do nothing;

-- Reset passwords on re-run so `make seed` always restores the known login.
update users
set password = '$2b$10$xob6seN/wqE0ZqTH6cCK6.OTHAP1Yf9ZzaJTYiYqSmpPHd.g8sDPi',
    email_verified_at = coalesce(email_verified_at, now())
where username in ('alice', 'bob', 'demo');

-- +migrate Down
delete from users where username in ('alice', 'bob', 'demo');
