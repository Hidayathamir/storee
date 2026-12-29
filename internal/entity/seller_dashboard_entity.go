package entity

import "time"

// ShopTimeZone is the zone in which a day of a shop starts and ends (WIB).
var ShopTimeZone = time.FixedZone("WIB", 7*60*60)

// SoldStatuses are the statuses of an order that is paid and not cancelled or refunded.
var SoldStatuses = []string{OrderStatusPaid, OrderStatusShipped, OrderStatusReturnRequested, OrderStatusReturnDisputed, OrderStatusCompleted}

// SellerDay holds the sales of one day.
type SellerDay struct {
	Day    string `gorm:"column:day"`
	Orders int64  `gorm:"column:orders"`
	Units  int64  `gorm:"column:units"`
	Sales  int64  `gorm:"column:sales"`
}

// SellerBestProduct holds the sales of one product.
type SellerBestProduct struct {
	ProductID   int64  `gorm:"column:product_id"`
	ProductName string `gorm:"column:product_name"`
	ImageURL    string `gorm:"column:image_url"`
	Units       int64  `gorm:"column:units"`
	Sales       int64  `gorm:"column:sales"`
}

// SellerToDo counts what waits for the seller.
type SellerToDo struct {
	ToShip            int64 `gorm:"column:to_ship"`
	Returns           int64 `gorm:"column:returns"`
	UnansweredReviews int64 `gorm:"column:unanswered_reviews"`
	SoldOut           int64 `gorm:"column:sold_out"`
}
