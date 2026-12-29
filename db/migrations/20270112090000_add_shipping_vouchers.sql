-- +migrate Up
alter table vouchers
    drop constraint vouchers_discount_type_check,
    add constraint vouchers_discount_type_check check (discount_type in ('amount', 'percent', 'shipping'));
alter table orders
    add column shipping_voucher_id   bigint references vouchers (id) on delete set null,
    add column shipping_voucher_code text   not null default '',
    add column shipping_discount     bigint not null default 0 check (shipping_discount >= 0);
create index idx_orders_shipping_voucher_id on orders (shipping_voucher_id) where shipping_voucher_id is not null;

-- +migrate Down
-- Without the columns the total of an order would not match its parts.
-- +migrate StatementBegin
do $$
begin
    if exists (select 1 from vouchers where discount_type = 'shipping') then
        raise exception 'cannot go back: there are free shipping vouchers';
    end if;
end
$$;
-- +migrate StatementEnd
alter table orders
    drop column shipping_voucher_id,
    drop column shipping_voucher_code,
    drop column shipping_discount;
alter table vouchers
    drop constraint vouchers_discount_type_check,
    add constraint vouchers_discount_type_check check (discount_type in ('amount', 'percent'));
