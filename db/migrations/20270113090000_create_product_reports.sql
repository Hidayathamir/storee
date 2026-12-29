-- +migrate Up
alter table products
    add column removed_reason text    not null default '',
    add column removed_draft  boolean not null default false;
create table product_reports
(
    id          bigserial   primary key,
    product_id  bigint      not null references products (id) on delete cascade,
    reporter_id bigint      not null references users (id) on delete cascade,
    reason      varchar(20) not null,
    note        text        not null default '',
    resolved_at timestamptz,
    resolved_by bigint      references users (id) on delete set null,
    created_at  timestamptz not null default now(),
    updated_at  timestamptz not null default now()
);
create unique index idx_product_reports_open on product_reports (reporter_id, product_id) where resolved_at is null;
create index idx_product_reports_product_id on product_reports (product_id);

-- +migrate Down
drop table product_reports;
-- The old code does not know the status, and a draft stays hidden.
update products set status = 'draft' where status = 'removed';
alter table products
    drop column removed_draft,
    drop column removed_reason;
