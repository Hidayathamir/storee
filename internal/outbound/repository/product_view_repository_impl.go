package repository

import (
	"context"
	"net/http"

	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"gorm.io/gorm"
)

const keptProductViews = 50

func (r *ProductViewRepositoryImpl) Save(ctx context.Context, db *gorm.DB, userID int64, productID int64) error {
	const caller = "repository.(*ProductViewRepositoryImpl).Save"
	const save = `
insert into product_views (user_id, product_id) values (@user, @product)
on conflict (user_id, product_id) do update set viewed_at = now()`
	const forget = `
delete from product_views
where user_id = @user and product_id in (
    select product_id from product_views where user_id = @user order by viewed_at desc, product_id desc offset @kept
)`
	args := map[string]any{"user": userID, "product": productID, "kept": keptProductViews}
	if err := db.WithContext(ctx).Exec(save, args).Error; err != nil {
		if isForeignKeyViolation(err) {
			err = errkit.SetMessage(errkit.SetCode(err, http.StatusNotFound), "product not found")
		}
		return errkit.AddFuncName(err, caller)
	}
	if err := db.WithContext(ctx).Exec(forget, args).Error; err != nil {
		return errkit.AddFuncName(err, caller)
	}
	return nil
}

func (r *ProductViewRepositoryImpl) FindViewedIDs(ctx context.Context, db *gorm.DB, ids *[]int64, userID int64, limit int) error {
	const q = `
select p.id
from product_views v
join products p on p.id = v.product_id
where v.user_id = @user and p.status = @active and p.deleted_at is null
order by v.viewed_at desc, p.id desc
limit @limit`
	args := map[string]any{"user": userID, "active": entity.ProductStatusActive, "limit": limit}
	if err := db.WithContext(ctx).Raw(q, args).Scan(ids).Error; err != nil {
		return errkit.AddFuncName(err, "repository.(*ProductViewRepositoryImpl).FindViewedIDs")
	}
	return nil
}

func (r *ProductViewRepositoryImpl) FindSimilarIDs(ctx context.Context, db *gorm.DB, ids *[]int64, productID int64, limit int) error {
	const q = `
select p.id
from products p
join products base on base.category_id = p.category_id and base.id <> p.id
where base.id = @product and p.status = @active and p.deleted_at is null
    and exists (select 1 from product_variants where product_id = p.id and stock > 0)
order by p.sold_count desc, p.id desc
limit @limit`
	args := map[string]any{"product": productID, "active": entity.ProductStatusActive, "limit": limit}
	if err := db.WithContext(ctx).Raw(q, args).Scan(ids).Error; err != nil {
		return errkit.AddFuncName(err, "repository.(*ProductViewRepositoryImpl).FindSimilarIDs")
	}
	return nil
}

func (r *ProductViewRepositoryImpl) FindSuggestedIDs(ctx context.Context, db *gorm.DB, ids *[]int64, userID int64, limit int) error {
	const q = `
with interest as (
    select p.category_id, count(*) as weight
    from (
        select product_id from product_views where user_id = @user
        union all
        select product_id from wishlist_items where user_id = @user
        union all
        select i.product_id from order_items i join orders o on o.id = i.order_id
        where o.user_id = @user and o.status = @completed
    ) seen
    join products p on p.id = seen.product_id
    group by p.category_id
), ranked as (
    select p.id, p.category_id, p.sold_count,
        row_number() over (partition by p.category_id order by p.sold_count desc, p.id desc) as place
    from products p
    where p.status = @active and p.deleted_at is null and p.seller_id is distinct from @user
        and exists (select 1 from product_variants where product_id = p.id and stock > 0)
)
select ranked.id
from ranked
left join interest on interest.category_id = ranked.category_id
order by ranked.place / (1.0 + coalesce(interest.weight, 0)), ranked.sold_count desc, ranked.id desc
limit @limit`
	args := map[string]any{"user": userID, "active": entity.ProductStatusActive, "completed": entity.OrderStatusCompleted, "limit": limit}
	if err := db.WithContext(ctx).Raw(q, args).Scan(ids).Error; err != nil {
		return errkit.AddFuncName(err, "repository.(*ProductViewRepositoryImpl).FindSuggestedIDs")
	}
	return nil
}
