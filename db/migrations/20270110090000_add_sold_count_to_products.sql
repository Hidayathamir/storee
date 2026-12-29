-- +migrate Up
alter table products add column sold_count bigint not null default 0;
update products set sold_count = sold.quantity
from (
    select order_items.product_id, sum(order_items.quantity) as quantity
    from order_items
    join orders on orders.id = order_items.order_id
    where orders.status = 'completed'
    group by order_items.product_id
) sold
where sold.product_id = products.id;

-- +migrate Down
alter table products drop column sold_count;
