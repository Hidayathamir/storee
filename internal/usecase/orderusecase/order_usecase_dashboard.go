package orderusecase

import (
	"context"
	"net/http"
	"time"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/validatorkit"
)

const maxBestProducts = 5

// SellerDashboard returns the sales of the seller's own shop, with the period before
// it to compare.
func (u *OrderUsecaseImpl) SellerDashboard(ctx context.Context, req dto.GetSellerDashboardRequest) (dto.SellerDashboardResponse, error) {
	if err := validatorkit.Validate.Struct(&req); err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.SellerDashboardResponse{}, errkit.AddFuncName(err, "orderusecase.(*OrderUsecaseImpl).SellerDashboard")
	}

	now := time.Now().In(entity.ShopTimeZone)
	start := time.Date(now.Year(), now.Month(), now.Day()-req.Days+1, 0, 0, 0, 0, entity.ShopTimeZone)

	days := []entity.SellerDay{}
	if err := u.OrderRepository.FindSellerDays(ctx, u.DB, &days, req.SellerID, start.AddDate(0, 0, -req.Days)); err != nil {
		return dto.SellerDashboardResponse{}, errkit.AddFuncName(err, "orderusecase.(*OrderUsecaseImpl).SellerDashboard")
	}
	products := []entity.SellerBestProduct{}
	if err := u.OrderRepository.FindSellerBestProducts(ctx, u.DB, &products, req.SellerID, start, maxBestProducts); err != nil {
		return dto.SellerDashboardResponse{}, errkit.AddFuncName(err, "orderusecase.(*OrderUsecaseImpl).SellerDashboard")
	}
	toDo := entity.SellerToDo{}
	if err := u.OrderRepository.FindSellerToDo(ctx, u.DB, &toDo, req.SellerID); err != nil {
		return dto.SellerDashboardResponse{}, errkit.AddFuncName(err, "orderusecase.(*OrderUsecaseImpl).SellerDashboard")
	}

	res := dto.SellerDashboardResponse{
		Days:         req.Days,
		ToDo:         dto.SellerToDo(toDo),
		Daily:        make([]dto.SellerDaySales, 0, req.Days),
		BestProducts: make([]dto.SellerBestProduct, 0, len(products)),
	}
	byDay := make(map[string]dto.SellerSales, len(days))
	firstDay := start.Format(time.DateOnly)
	for _, day := range days {
		sales := dto.SellerSales{Orders: day.Orders, Units: day.Units, Sales: day.Sales}
		byDay[day.Day] = sales
		if day.Day < firstDay {
			addSales(&res.Previous, sales)
		} else {
			addSales(&res.Current, sales)
		}
	}
	for i := range req.Days {
		date := start.AddDate(0, 0, i).Format(time.DateOnly)
		res.Daily = append(res.Daily, dto.SellerDaySales{Date: date, SellerSales: byDay[date]})
	}
	for _, product := range products {
		res.BestProducts = append(res.BestProducts, dto.SellerBestProduct(product))
	}
	return res, nil
}

func addSales(total *dto.SellerSales, day dto.SellerSales) {
	total.Orders += day.Orders
	total.Units += day.Units
	total.Sales += day.Sales
}
