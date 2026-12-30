package flashsaleusecase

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
	"github.com/Hidayathamir/storee/pkg/pagination"
	"github.com/Hidayathamir/storee/pkg/validatorkit"
	"gorm.io/gorm"
)

const (
	defaultListLimit = 20
	maxListLimit     = 100
)

func (u *FlashSaleUsecaseImpl) Create(ctx context.Context, req dto.CreateFlashSaleRequest) (dto.FlashSaleResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.FlashSaleResponse{}, errkit.AddFuncName(err, "flashsaleusecase.(*FlashSaleUsecaseImpl).Create")
	}

	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" {
		err := errkit.SetMessage(errkit.SetCode(errors.New("flash sale name is required"), http.StatusBadRequest), "flash sale name is required")
		return dto.FlashSaleResponse{}, errkit.AddFuncName(err, "flashsaleusecase.(*FlashSaleUsecaseImpl).Create")
	}
	if !req.EndsAt.After(req.StartsAt) {
		err := errkit.SetMessage(errkit.SetCode(errors.New("flash sale must end after it starts"), http.StatusBadRequest), "flash sale must end after it starts")
		return dto.FlashSaleResponse{}, errkit.AddFuncName(err, "flashsaleusecase.(*FlashSaleUsecaseImpl).Create")
	}
	if !req.EndsAt.After(time.Now()) {
		return dto.FlashSaleResponse{}, errkit.AddFuncName(failure(http.StatusBadRequest, "the flash sale must end in the future"), "flashsaleusecase.(*FlashSaleUsecaseImpl).Create")
	}
	if err := validateFlashVariants(req.Variants, "flashsaleusecase.(*FlashSaleUsecaseImpl).Create"); err != nil {
		return dto.FlashSaleResponse{}, err
	}

	sale := entity.FlashSale{}
	converter.DtoCreateFlashSaleRequestToEntityFlashSale(req, &sale)

	err = u.DB.Transaction(func(tx *gorm.DB) error {
		for _, v := range req.Variants {
			variant := entity.ProductVariant{}
			if err := u.ProductVariantRepository.FindByID(ctx, tx, &variant, v.VariantID); err != nil {
				return errkit.AddFuncName(err, "flashsaleusecase.(*FlashSaleUsecaseImpl).Create")
			}
			product := entity.Product{}
			if err := u.ProductRepository.FindByID(ctx, tx, &product, variant.ProductID); err != nil {
				return errkit.AddFuncName(err, "flashsaleusecase.(*FlashSaleUsecaseImpl).Create")
			}
			if err := req.Actor.Authorize(product.SellerID); err != nil {
				return errkit.AddFuncName(err, "flashsaleusecase.(*FlashSaleUsecaseImpl).Create")
			}
			if v.FlashPrice >= variant.Price {
				err := errkit.SetMessage(errkit.SetCode(errors.New("flash price must be below regular price"), http.StatusBadRequest), "flash price must be below regular price")
				return errkit.AddFuncName(err, "flashsaleusecase.(*FlashSaleUsecaseImpl).Create")
			}
			if v.FlashStock > variant.Stock {
				err := errkit.SetMessage(errkit.SetCode(errors.New("flash stock exceeds variant stock"), http.StatusBadRequest), "flash stock exceeds variant stock")
				return errkit.AddFuncName(err, "flashsaleusecase.(*FlashSaleUsecaseImpl).Create")
			}
		}
		if err := u.checkOtherSales(ctx, tx, sale); err != nil {
			return errkit.AddFuncName(err, "flashsaleusecase.(*FlashSaleUsecaseImpl).Create")
		}
		if err := u.FlashSaleRepository.Create(ctx, tx, &sale); err != nil {
			return errkit.AddFuncName(err, "flashsaleusecase.(*FlashSaleUsecaseImpl).Create")
		}
		return nil
	})
	if err != nil {
		return dto.FlashSaleResponse{}, errkit.AddFuncName(err, "flashsaleusecase.(*FlashSaleUsecaseImpl).Create")
	}

	created := entity.FlashSale{}
	if err := u.FlashSaleRepository.FindByID(ctx, u.DB, &created, sale.ID); err != nil {
		return dto.FlashSaleResponse{}, errkit.AddFuncName(err, "flashsaleusecase.(*FlashSaleUsecaseImpl).Create")
	}

	res := dto.FlashSaleResponse{}
	converter.EntityFlashSaleToDtoFlashSaleResponse(created, &res)
	return res, nil
}

func (u *FlashSaleUsecaseImpl) Update(ctx context.Context, req dto.UpdateFlashSaleRequest) (dto.FlashSaleResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.FlashSaleResponse{}, errkit.AddFuncName(err, "flashsaleusecase.(*FlashSaleUsecaseImpl).Update")
	}

	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" {
		err := errkit.SetMessage(errkit.SetCode(errors.New("flash sale name is required"), http.StatusBadRequest), "flash sale name is required")
		return dto.FlashSaleResponse{}, errkit.AddFuncName(err, "flashsaleusecase.(*FlashSaleUsecaseImpl).Update")
	}
	if !req.EndsAt.After(req.StartsAt) {
		err := errkit.SetMessage(errkit.SetCode(errors.New("flash sale must end after it starts"), http.StatusBadRequest), "flash sale must end after it starts")
		return dto.FlashSaleResponse{}, errkit.AddFuncName(err, "flashsaleusecase.(*FlashSaleUsecaseImpl).Update")
	}
	if !req.EndsAt.After(time.Now()) {
		return dto.FlashSaleResponse{}, errkit.AddFuncName(failure(http.StatusBadRequest, "the flash sale must end in the future"), "flashsaleusecase.(*FlashSaleUsecaseImpl).Update")
	}

	sale := entity.FlashSale{}
	txErr := u.DB.Transaction(func(tx *gorm.DB) error {
		if err := u.FlashSaleRepository.FindByIDForUpdate(ctx, tx, &sale, req.ID); err != nil {
			return errkit.AddFuncName(err, "flashsaleusecase.(*FlashSaleUsecaseImpl).Update")
		}
		if err := req.Actor.Authorize(sale.SellerID); err != nil {
			return errkit.AddFuncName(err, "flashsaleusecase.(*FlashSaleUsecaseImpl).Update")
		}
		converter.DtoUpdateFlashSaleRequestToEntityFlashSale(req, &sale)
		if err := u.checkOtherSales(ctx, tx, sale); err != nil {
			return errkit.AddFuncName(err, "flashsaleusecase.(*FlashSaleUsecaseImpl).Update")
		}
		if err := u.FlashSaleRepository.Update(ctx, tx, &sale); err != nil {
			return errkit.AddFuncName(err, "flashsaleusecase.(*FlashSaleUsecaseImpl).Update")
		}
		return nil
	})
	if txErr != nil {
		return dto.FlashSaleResponse{}, errkit.AddFuncName(txErr, "flashsaleusecase.(*FlashSaleUsecaseImpl).Update")
	}

	updated := entity.FlashSale{}
	if err := u.FlashSaleRepository.FindByID(ctx, u.DB, &updated, req.ID); err != nil {
		return dto.FlashSaleResponse{}, errkit.AddFuncName(err, "flashsaleusecase.(*FlashSaleUsecaseImpl).Update")
	}

	res := dto.FlashSaleResponse{}
	converter.EntityFlashSaleToDtoFlashSaleResponse(updated, &res)
	return res, nil
}

func (u *FlashSaleUsecaseImpl) Delete(ctx context.Context, req dto.DeleteFlashSaleRequest) error {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return errkit.AddFuncName(err, "flashsaleusecase.(*FlashSaleUsecaseImpl).Delete")
	}

	sale := entity.FlashSale{}
	if err := u.FlashSaleRepository.FindByID(ctx, u.DB, &sale, req.ID); err != nil {
		return errkit.AddFuncName(err, "flashsaleusecase.(*FlashSaleUsecaseImpl).Delete")
	}
	if err := req.Actor.Authorize(sale.SellerID); err != nil {
		return errkit.AddFuncName(err, "flashsaleusecase.(*FlashSaleUsecaseImpl).Delete")
	}

	if err := u.FlashSaleRepository.Delete(ctx, u.DB, &sale); err != nil {
		return errkit.AddFuncName(err, "flashsaleusecase.(*FlashSaleUsecaseImpl).Delete")
	}
	return nil
}

func (u *FlashSaleUsecaseImpl) GetByID(ctx context.Context, req dto.GetFlashSaleRequest) (dto.FlashSaleResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.FlashSaleResponse{}, errkit.AddFuncName(err, "flashsaleusecase.(*FlashSaleUsecaseImpl).GetByID")
	}

	sale := entity.FlashSale{}
	if err := u.FlashSaleRepository.FindByID(ctx, u.DB, &sale, req.ID); err != nil {
		return dto.FlashSaleResponse{}, errkit.AddFuncName(err, "flashsaleusecase.(*FlashSaleUsecaseImpl).GetByID")
	}

	res := dto.FlashSaleResponse{}
	converter.EntityFlashSaleToDtoFlashSaleResponse(sale, &res)
	return res, nil
}

func (u *FlashSaleUsecaseImpl) List(ctx context.Context, req dto.ListFlashSalesRequest) (dto.ListFlashSalesResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.ListFlashSalesResponse{}, errkit.AddFuncName(err, "flashsaleusecase.(*FlashSaleUsecaseImpl).List")
	}

	cursor, hasCursor, derr := pagination.Decode(req.Cursor)
	if derr != nil {
		derr = errkit.SetCode(derr, http.StatusBadRequest)
		return dto.ListFlashSalesResponse{}, errkit.AddFuncName(derr, "flashsaleusecase.(*FlashSaleUsecaseImpl).List")
	}

	limit := req.Limit
	if limit <= 0 {
		limit = defaultListLimit
	}
	if limit > maxListLimit {
		limit = maxListLimit
	}

	saleList := entity.FlashSaleList{}
	if err := u.FlashSaleRepository.FindPage(ctx, u.DB, &saleList, req.SellerID, cursor, hasCursor, limit+1); err != nil {
		return dto.ListFlashSalesResponse{}, errkit.AddFuncName(err, "flashsaleusecase.(*FlashSaleUsecaseImpl).List")
	}

	hasMore := len(saleList) > limit
	if hasMore {
		saleList = saleList[:limit]
	}

	items := make([]dto.FlashSaleResponse, 0, len(saleList))
	for _, sale := range saleList {
		res := dto.FlashSaleResponse{}
		converter.EntityFlashSaleToDtoFlashSaleResponse(sale, &res)
		items = append(items, res)
	}

	nextCursor := ""
	if hasMore && len(saleList) > 0 {
		last := saleList[len(saleList)-1]
		nextCursor = pagination.Encode(pagination.Cursor{CreatedAt: last.CreatedAt, ID: last.ID})
	}

	return dto.ListFlashSalesResponse{Items: items, NextCursor: nextCursor, HasMore: hasMore}, nil
}

func failure(code int, message string) error {
	return errkit.SetMessage(errkit.SetCode(errors.New(message), code), message)
}

// checkOtherSales refuses a sale with a variant that has another sale at the same time.
func (u *FlashSaleUsecaseImpl) checkOtherSales(ctx context.Context, tx *gorm.DB, sale entity.FlashSale) error {
	const site = "flashsaleusecase.(*FlashSaleUsecaseImpl).checkOtherSales"
	ids := make([]int64, 0, len(sale.Variants))
	for _, variant := range sale.Variants {
		ids = append(ids, variant.VariantID)
	}
	slices.Sort(ids)
	// The reason the variants are locked in id order is because two new sales with the same variant must wait for each other without a deadlock.
	for _, id := range ids {
		if err := u.ProductVariantRepository.FindByIDForUpdate(ctx, tx, &entity.ProductVariant{}, id); err != nil {
			return errkit.AddFuncName(err, site)
		}
	}
	taken := []int64{}
	if err := u.FlashSaleRepository.FindOverlapping(ctx, tx, &taken, sale); err != nil {
		return errkit.AddFuncName(err, site)
	}
	if len(taken) > 0 {
		return errkit.AddFuncName(failure(http.StatusConflict, "a product is in another flash sale at this time"), site)
	}
	return nil
}

func validateFlashVariants(variants []dto.FlashSaleVariantRequest, caller string) error {
	seen := make(map[int64]struct{}, len(variants))
	for _, v := range variants {
		if _, dup := seen[v.VariantID]; dup {
			err := errkit.SetMessage(errkit.SetCode(errors.New("duplicate flash sale variant"), http.StatusBadRequest), "duplicate flash sale variant")
			return errkit.AddFuncName(err, caller)
		}
		seen[v.VariantID] = struct{}{}
	}
	return nil
}
