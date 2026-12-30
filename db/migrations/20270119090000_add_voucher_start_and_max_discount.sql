-- +migrate Up
alter table vouchers
    add column starts_at timestamptz not null default now(),
    add column max_discount bigint not null default 0 check (max_discount >= 0);
update vouchers set starts_at = created_at;
update vouchers set code = upper(code) where deleted_at is null;

-- +migrate Down
alter table vouchers
    drop column max_discount,
    drop column starts_at;
