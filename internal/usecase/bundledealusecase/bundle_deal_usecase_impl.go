package bundledealusecase

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/Hidayathamir/storee/internal/converter"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/validatorkit"
	"gorm.io/gorm"
)

const maxListedDeals = 50

// Create starts or plans a deal. A product is in one deal at a time, so the discount of a
// cart is clear.
func (u *BundleDealUsecaseImpl) Create(ctx context.Context, req dto.CreateBundleDealRequest) error {
	const site = "bundledealusecase.(*BundleDealUsecaseImpl).Create"
	req.Name = strings.TrimSpace(req.Name)
	if err := validatorkit.Validate.Struct(&req); err != nil {
		return errkit.AddFuncName(errkit.SetCode(err, http.StatusBadRequest), site)
	}
	if !req.EndsAt.After(time.Now()) {
		return errkit.AddFuncName(failure(http.StatusBadRequest, "the deal must end in the future"), site)
	}
	deal := entity.BundleDeal{SellerID: req.SellerID}
	applyRequest(&deal, req)
	err := u.DB.Transaction(func(tx *gorm.DB) error {
		if err := u.checkProducts(ctx, tx, deal); err != nil {
			return errkit.AddFuncName(err, site)
		}
		if err := u.BundleDealRepository.Create(ctx, tx, &deal); err != nil {
			return errkit.AddFuncName(err, site)
		}
		return nil
	})
	if err != nil {
		return errkit.AddFuncName(err, site)
	}
	return nil
}

// Update changes a planned or a running deal. Orders keep the discount that they got.
func (u *BundleDealUsecaseImpl) Update(ctx context.Context, req dto.UpdateBundleDealRequest) error {
	const site = "bundledealusecase.(*BundleDealUsecaseImpl).Update"
	req.Name = strings.TrimSpace(req.Name)
	if err := validatorkit.Validate.Struct(&req); err != nil {
		return errkit.AddFuncName(errkit.SetCode(err, http.StatusBadRequest), site)
	}
	err := u.DB.Transaction(func(tx *gorm.DB) error {
		deal := entity.BundleDeal{}
		if err := u.BundleDealRepository.FindByIDForUpdate(ctx, tx, &deal, req.ID, req.SellerID); err != nil {
			return errkit.AddFuncName(err, site)
		}
		before := deal
		applyRequest(&deal, req.CreateBundleDealRequest)
		if err := checkChange(before, deal, time.Now()); err != nil {
			return errkit.AddFuncName(err, site)
		}
		if err := u.checkProducts(ctx, tx, deal); err != nil {
			return errkit.AddFuncName(err, site)
		}
		if err := u.BundleDealRepository.Update(ctx, tx, &deal); err != nil {
			return errkit.AddFuncName(err, site)
		}
		return nil
	})
	if err != nil {
		return errkit.AddFuncName(err, site)
	}
	return nil
}

func applyRequest(deal *entity.BundleDeal, req dto.CreateBundleDealRequest) {
	deal.Name, deal.MinQuantity, deal.Percent = req.Name, req.MinQuantity, req.Percent
	deal.StartsAt, deal.EndsAt = req.StartsAt, req.EndsAt
	deal.SetProductIDs(slices.Sorted(slices.Values(req.ProductIDs)))
}

// checkChange protects the buyers who already saw a running deal: its discount stays, and it
// can only end earlier. A planned deal can change completely, and an ended deal cannot change.
func checkChange(before entity.BundleDeal, after entity.BundleDeal, now time.Time) error {
	const site = "bundledealusecase.checkChange"
	if !before.EndsAt.After(now) {
		return errkit.AddFuncName(failure(http.StatusConflict, "the deal ended, make a new one"), site)
	}
	if !after.EndsAt.After(now) {
		return errkit.AddFuncName(failure(http.StatusBadRequest, "the deal must end in the future"), site)
	}
	if before.StartsAt.After(now) {
		return nil
	}
	if !after.StartsAt.Equal(before.StartsAt) || after.MinQuantity != before.MinQuantity || after.Percent != before.Percent {
		return errkit.AddFuncName(failure(http.StatusConflict, "a running deal keeps its start and its discount"), site)
	}
	if after.EndsAt.After(before.EndsAt) {
		return errkit.AddFuncName(failure(http.StatusConflict, "a running deal can only end earlier"), site)
	}
	return nil
}

// checkProducts locks the products of the deal. They must belong to the seller and be in no
// other deal at the same time.
func (u *BundleDealUsecaseImpl) checkProducts(ctx context.Context, tx *gorm.DB, deal entity.BundleDeal) error {
	const site = "bundledealusecase.(*BundleDealUsecaseImpl).checkProducts"
	// The reason the products are locked in id order is because two deals with the same product must wait for each other without a deadlock.
	for _, id := range deal.ProductIDs() {
		product := entity.Product{}
		if err := u.ProductRepository.FindByIDForUpdate(ctx, tx, &product, id); err != nil {
			return errkit.AddFuncName(err, site)
		}
		if product.SellerID == nil || *product.SellerID != deal.SellerID {
			return errkit.AddFuncName(failure(http.StatusForbidden, "only the owning seller may do this"), site)
		}
	}
	taken := []int64{}
	if err := u.BundleDealRepository.FindOverlapping(ctx, tx, &taken, deal); err != nil {
		return errkit.AddFuncName(err, site)
	}
	if len(taken) > 0 {
		return errkit.AddFuncName(failure(http.StatusConflict, "a product is in another deal at this time"), site)
	}
	return nil
}

func (u *BundleDealUsecaseImpl) Delete(ctx context.Context, req dto.DeleteBundleDealRequest) error {
	const site = "bundledealusecase.(*BundleDealUsecaseImpl).Delete"
	if err := validatorkit.Validate.Struct(&req); err != nil {
		return errkit.AddFuncName(errkit.SetCode(err, http.StatusBadRequest), site)
	}
	if err := u.BundleDealRepository.Delete(ctx, u.DB, req.ID, req.SellerID); err != nil {
		return errkit.AddFuncName(err, site)
	}
	return nil
}

func (u *BundleDealUsecaseImpl) ListOwn(ctx context.Context, req dto.ListBundleDealsRequest) (dto.ListBundleDealsResponse, error) {
	const site = "bundledealusecase.(*BundleDealUsecaseImpl).ListOwn"
	if err := validatorkit.Validate.Struct(&req); err != nil {
		return dto.ListBundleDealsResponse{}, errkit.AddFuncName(errkit.SetCode(err, http.StatusBadRequest), site)
	}
	deals := entity.BundleDealList{}
	if err := u.BundleDealRepository.FindBySellerID(ctx, u.DB, &deals, req.SellerID, maxListedDeals); err != nil {
		return dto.ListBundleDealsResponse{}, errkit.AddFuncName(err, site)
	}
	res, err := u.toResponse(ctx, deals, true)
	if err != nil {
		return dto.ListBundleDealsResponse{}, errkit.AddFuncName(err, site)
	}
	return res, nil
}

// ListOfProduct returns the deal of a product that runs now, for its page.
func (u *BundleDealUsecaseImpl) ListOfProduct(ctx context.Context, req dto.ListProductBundleDealsRequest) (dto.ListBundleDealsResponse, error) {
	const site = "bundledealusecase.(*BundleDealUsecaseImpl).ListOfProduct"
	if err := validatorkit.Validate.Struct(&req); err != nil {
		return dto.ListBundleDealsResponse{}, errkit.AddFuncName(errkit.SetCode(err, http.StatusBadRequest), site)
	}
	deals := entity.BundleDealList{}
	if err := u.BundleDealRepository.FindActive(ctx, u.DB, &deals, []int64{req.ProductID}, time.Now()); err != nil {
		return dto.ListBundleDealsResponse{}, errkit.AddFuncName(err, site)
	}
	res, err := u.toResponse(ctx, deals, false)
	if err != nil {
		return dto.ListBundleDealsResponse{}, errkit.AddFuncName(err, site)
	}
	return res, nil
}

func (u *BundleDealUsecaseImpl) toResponse(ctx context.Context, deals entity.BundleDealList, isOwner bool) (dto.ListBundleDealsResponse, error) {
	ids := []int64{}
	for _, deal := range deals {
		ids = append(ids, deal.ProductIDs()...)
	}
	products := entity.ProductList{}
	if err := u.ProductRepository.FindByIDs(ctx, u.DB, &products, ids); err != nil {
		return dto.ListBundleDealsResponse{}, errkit.AddFuncName(err, "bundledealusecase.(*BundleDealUsecaseImpl).toResponse")
	}
	if err := u.FlashSaleRepository.AttachActiveForProducts(ctx, u.DB, &products, time.Now()); err != nil {
		return dto.ListBundleDealsResponse{}, errkit.AddFuncName(err, "bundledealusecase.(*BundleDealUsecaseImpl).toResponse")
	}
	byID := make(map[int64]entity.Product, len(products))
	for _, product := range products {
		if isOwner || product.Status == entity.ProductStatusActive {
			byID[product.ID] = product
		}
	}
	res := dto.ListBundleDealsResponse{Items: make([]dto.BundleDealResponse, len(deals))}
	for i, deal := range deals {
		converter.EntityBundleDealToDtoBundleDealResponse(deal, byID, &res.Items[i])
	}
	return res, nil
}

func failure(code int, message string) error {
	return errkit.SetMessage(errkit.SetCode(errors.New(message), code), message)
}
