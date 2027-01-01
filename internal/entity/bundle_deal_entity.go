package entity

import (
	"time"

	"github.com/Hidayathamir/storee/pkg/constant/table"
)

// BundleDeal is a discount of one shop: who buys MinQuantity units or more of its products
// pays Percent less for them.
type BundleDeal struct {
	ID          int64               `gorm:"column:id;primaryKey"`
	SellerID    int64               `gorm:"column:seller_id"`
	Name        string              `gorm:"column:name"`
	MinQuantity int64               `gorm:"column:min_quantity"`
	Percent     int64               `gorm:"column:percent"`
	StartsAt    time.Time           `gorm:"column:starts_at"`
	EndsAt      time.Time           `gorm:"column:ends_at"`
	CreatedAt   time.Time           `gorm:"column:created_at;autoCreateTime"`
	Products    []BundleDealProduct `gorm:"foreignKey:DealID;references:ID"`
}

func (d *BundleDeal) TableName() string {
	return table.BundleDeal
}

// SetProductIDs replaces the products of the deal.
func (d *BundleDeal) SetProductIDs(ids []int64) {
	d.Products = make([]BundleDealProduct, len(ids))
	for i, id := range ids {
		d.Products[i] = BundleDealProduct{DealID: d.ID, ProductID: id}
	}
}

// ProductIDs returns the products of the deal.
func (d *BundleDeal) ProductIDs() []int64 {
	ids := make([]int64, len(d.Products))
	for i, product := range d.Products {
		ids[i] = product.ProductID
	}
	return ids
}

type BundleDealProduct struct {
	DealID    int64 `gorm:"column:deal_id;primaryKey"`
	ProductID int64 `gorm:"column:product_id;primaryKey"`
}

func (p *BundleDealProduct) TableName() string {
	return table.BundleDealProduct
}

// BundleLine is the part of a cart row that a deal can discount: the units at the regular
// price and what they cost together.
type BundleLine struct {
	ProductID int64
	Quantity  int64
	Amount    int64
}

type BundleDealList []BundleDeal

// Discounts returns the discount for each seller. The cart and the checkout both use it, so
// the buyer pays the price that the cart showed.
func (l BundleDealList) Discounts(lines []BundleLine) map[int64]int64 {
	discounts := map[int64]int64{}
	for _, deal := range l {
		inDeal := map[int64]bool{}
		for _, id := range deal.ProductIDs() {
			inDeal[id] = true
		}
		var quantity, amount int64
		for _, line := range lines {
			if inDeal[line.ProductID] {
				quantity += line.Quantity
				amount += line.Amount
			}
		}
		if quantity >= deal.MinQuantity {
			// The reason the division comes first is because amount * percent can exceed int64.
			discounts[deal.SellerID] += amount/100*deal.Percent + amount%100*deal.Percent/100
		}
	}
	return discounts
}
