-- +migrate Up
alter table order_items
    add column image_url text not null default '';
-- Backfill from each product's first image (lowest position, then id);
-- products without images keep the empty default.
update order_items oi
set image_url = first_image.image_url
from (
    select distinct on (product_id) product_id, image_url
    from product_images
    order by product_id, position, id
) as first_image
where oi.product_id = first_image.product_id
  and oi.image_url = '';

-- +migrate Down
alter table order_items
    drop column image_url;
