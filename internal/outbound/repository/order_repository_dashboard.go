package repository

import (
	"context"
	"time"

	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"gorm.io/gorm"
)

// FindSellerDays adds the sold orders of a shop per day of payment. A day without
// orders is not in the list.
func (r *OrderRepositoryImpl) FindSellerDays(ctx context.Context, db *gorm.DB, days *[]entity.SellerDay, sellerID int64, since time.Time) error {
	const q = `
select
    to_char(p.paid_at at time zone interval '+07:00', 'YYYY-MM-DD') as day,
    count(*) as orders,
    sum(i.units)::bigint as units,
    sum(o.seller_amount)::bigint as sales
from orders o
join payments p on p.checkout_id = o.checkout_id
cross join lateral (select coalesce(sum(quantity), 0) as units from order_items where order_id = o.id) i
where o.seller_id = @seller and o.status in @statuses and p.paid_at >= @since
group by 1
order by 1`
	args := map[string]any{"seller": sellerID, "statuses": entity.SoldStatuses, "since": since}
	if err := db.WithContext(ctx).Raw(q, args).Scan(days).Error; err != nil {
		return errkit.AddFuncName(err, "repository.(*OrderRepositoryImpl).FindSellerDays")
	}
	return nil
}

// FindSellerBestProducts lists the products of a shop that sold the most units. The
// name and the image are those of the latest order.
func (r *OrderRepositoryImpl) FindSellerBestProducts(ctx context.Context, db *gorm.DB, products *[]entity.SellerBestProduct, sellerID int64, since time.Time, limit int) error {
	const q = `
select
    i.product_id,
    (array_agg(i.product_name order by i.id desc))[1] as product_name,
    (array_agg(i.image_url order by i.id desc))[1] as image_url,
    sum(i.quantity)::bigint as units,
    sum((i.quantity - i.flash_quantity) * i.unit_price + i.flash_quantity * coalesce(i.flash_sale_price, i.unit_price))::bigint as sales
from orders o
join payments p on p.checkout_id = o.checkout_id
join order_items i on i.order_id = o.id
where o.seller_id = @seller and o.status in @statuses and p.paid_at >= @since
group by i.product_id
order by units desc, sales desc, i.product_id
limit @limit`
	args := map[string]any{"seller": sellerID, "statuses": entity.SoldStatuses, "since": since, "limit": limit}
	if err := db.WithContext(ctx).Raw(q, args).Scan(products).Error; err != nil {
		return errkit.AddFuncName(err, "repository.(*OrderRepositoryImpl).FindSellerBestProducts")
	}
	return nil
}

// FindSellerToDo counts the orders, returns and reviews that wait for the seller, and
// the active products without stock.
func (r *OrderRepositoryImpl) FindSellerToDo(ctx context.Context, db *gorm.DB, toDo *entity.SellerToDo, sellerID int64) error {
	const q = `
select
    (select count(*) from orders where seller_id = @seller and status = @paid) as to_ship,
    (select count(*) from orders where seller_id = @seller and status = @returning) as returns,
    (select count(*) from product_reviews r join products p on p.id = r.product_id
        where p.seller_id = @seller and p.deleted_at is null and r.seller_reply = '') as unanswered_reviews,
    (select count(*) from products p
        where p.seller_id = @seller and p.status = 'active' and p.deleted_at is null
        and not exists (select 1 from product_variants v where v.product_id = p.id and v.deleted_at is null and v.stock > 0)) as sold_out`
	args := map[string]any{"seller": sellerID, "paid": entity.OrderStatusPaid, "returning": entity.OrderStatusReturnRequested}
	if err := db.WithContext(ctx).Raw(q, args).Scan(toDo).Error; err != nil {
		return errkit.AddFuncName(err, "repository.(*OrderRepositoryImpl).FindSellerToDo")
	}
	return nil
}
