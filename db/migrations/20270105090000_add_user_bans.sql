-- +migrate Up
alter table users
    add column banned_at  timestamptz,
    add column ban_reason text not null default '',
    add column banned_by  bigint references users (id) on delete set null;
create index idx_users_banned on users (id) where banned_at is not null;

alter table refunds drop constraint refunds_reason_check;
alter table refunds add constraint refunds_reason_check check (reason in ('late_payment', 'not_shipped', 'returned', 'shop_closed'));

-- +migrate Down
update refunds set reason = 'not_shipped' where reason = 'shop_closed';
alter table refunds drop constraint refunds_reason_check;
alter table refunds add constraint refunds_reason_check check (reason in ('late_payment', 'not_shipped', 'returned'));

update products set status = 'draft' where status = 'banned';

drop index idx_users_banned;
alter table users
    drop column banned_by,
    drop column ban_reason,
    drop column banned_at;
