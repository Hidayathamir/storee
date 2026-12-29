-- +migrate Up
create table bundle_deals
(
    id           bigserial   primary key,
    seller_id    bigint      not null references users (id) on delete cascade,
    name         text        not null,
    min_quantity bigint      not null check (min_quantity between 2 and 100),
    percent      bigint      not null check (percent between 1 and 99),
    starts_at    timestamptz not null,
    ends_at      timestamptz not null,
    created_at   timestamptz not null default now(),
    check (ends_at > starts_at)
);
create index idx_bundle_deals_seller_id on bundle_deals (seller_id, id);
create table bundle_deal_products
(
    deal_id    bigint not null references bundle_deals (id) on delete cascade,
    product_id bigint not null references products (id) on delete cascade,
    primary key (deal_id, product_id)
);
create index idx_bundle_deal_products_product_id on bundle_deal_products (product_id);
alter table orders add column bundle_discount bigint not null default 0 check (bundle_discount >= 0);

-- +migrate Down
alter table orders drop column bundle_discount;
drop table bundle_deal_products;
drop table bundle_deals;
