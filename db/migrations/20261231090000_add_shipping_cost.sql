-- +migrate Up
alter table products add column weight_grams bigint not null default 1000 check (weight_grams between 1 and 100000);

-- Old orders had no shipping cost, so the defaults are correct for them.
alter table orders add column shipping_cost bigint not null default 0 check (shipping_cost >= 0);
alter table orders add column shipping_courier varchar(100) not null default '';
alter table orders add column shipping_service varchar(100) not null default '';

-- +migrate Down
-- The total of an order contains its shipping cost, so going back would hide a part of what the buyer paid.
-- +migrate StatementBegin
do $$
begin
    if exists (select 1 from orders where shipping_cost > 0) then
        raise exception 'cannot go back: there are orders with a shipping cost';
    end if;
end
$$;
-- +migrate StatementEnd
alter table orders drop column shipping_service;
alter table orders drop column shipping_courier;
alter table orders drop column shipping_cost;
alter table products drop column weight_grams;
