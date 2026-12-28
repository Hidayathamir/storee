package productvariantusecase

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/Hidayathamir/storee/internal/converter"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/validatorkit"
	"gorm.io/gorm"
)

func (u *ProductVariantUsecaseImpl) Create(ctx context.Context, req dto.CreateProductVariantRequest) (dto.ProductVariantResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.ProductVariantResponse{}, errkit.AddFuncName(err, "productvariantusecase.(*ProductVariantUsecaseImpl).Create")
	}

	if err := validateOptions(req.Options, "productvariantusecase.(*ProductVariantUsecaseImpl).Create"); err != nil {
		return dto.ProductVariantResponse{}, err
	}

	product := entity.Product{}
	if err := u.ProductRepository.FindByID(ctx, u.DB, &product, req.ProductID); err != nil {
		return dto.ProductVariantResponse{}, errkit.AddFuncName(err, "productvariantusecase.(*ProductVariantUsecaseImpl).Create")
	}

	variant := entity.ProductVariant{}
	converter.DtoCreateProductVariantRequestToEntityProductVariant(req, &variant)

	if err := u.ProductVariantRepository.Create(ctx, u.DB, &variant); err != nil {
		return dto.ProductVariantResponse{}, errkit.AddFuncName(err, "productvariantusecase.(*ProductVariantUsecaseImpl).Create")
	}

	created := entity.ProductVariant{}
	if err := u.ProductVariantRepository.FindByID(ctx, u.DB, &created, variant.ID); err != nil {
		return dto.ProductVariantResponse{}, errkit.AddFuncName(err, "productvariantusecase.(*ProductVariantUsecaseImpl).Create")
	}
	if err := u.attachFlash(ctx, &created); err != nil {
		return dto.ProductVariantResponse{}, errkit.AddFuncName(err, "productvariantusecase.(*ProductVariantUsecaseImpl).Create")
	}

	u.indexProduct(ctx, created.ProductID)

	res := dto.ProductVariantResponse{}
	converter.EntityProductVariantToDtoProductVariantResponse(created, &res)
	return res, nil
}

// The reason every variant mutation reindexes its product is because the search document carries min price, total stock and in_stock derived from variants, so a variant created after the product would leave a priceless, stockless document that sorts last under price sorts and breaks monotonic order.
func (u *ProductVariantUsecaseImpl) indexProduct(ctx context.Context, productID int64) {
	if u.VariantProductWriter == nil {
		return
	}
	product := entity.Product{}
	if err := u.ProductRepository.FindByID(ctx, u.DB, &product, productID); err != nil {
		logkit.Logger.WithContext(ctx).WithError(err).Warn("product variant search reindex load failed")
		return
	}
	list := entity.ProductList{product}
	if err := u.ProductRepository.AttachMinPrices(ctx, u.DB, &list); err != nil {
		logkit.Logger.WithContext(ctx).WithError(err).Warn("product variant search reindex price failed")
	} else {
		product = list[0]
	}
	doc := converter.EntityProductToDtoProductSearchDocument(product)
	if err := u.VariantProductWriter.IndexProduct(ctx, doc); err != nil {
		logkit.Logger.WithContext(ctx).WithError(err).Warn("product variant search reindex failed")
	}
}

func (u *ProductVariantUsecaseImpl) Update(ctx context.Context, req dto.UpdateProductVariantRequest) (dto.ProductVariantResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.ProductVariantResponse{}, errkit.AddFuncName(err, "productvariantusecase.(*ProductVariantUsecaseImpl).Update")
	}

	if err := validateOptions(req.Options, "productvariantusecase.(*ProductVariantUsecaseImpl).Update"); err != nil {
		return dto.ProductVariantResponse{}, err
	}

	err = u.DB.Transaction(func(tx *gorm.DB) error {
		variant := entity.ProductVariant{}
		if err := u.ProductVariantRepository.FindByIDForUpdate(ctx, tx, &variant, req.ID); err != nil {
			return errkit.AddFuncName(err, "productvariantusecase.(*ProductVariantUsecaseImpl).Update")
		}

		if req.Stock != nil && *req.ExpectedStock != variant.Stock {
			err := errkit.SetMessage(errkit.SetCode(errors.New("stock changed"), http.StatusConflict), "stock changed, reload the variant and try again")
			return errkit.AddFuncName(err, "productvariantusecase.(*ProductVariantUsecaseImpl).Update")
		}

		converter.DtoUpdateProductVariantRequestToEntityProductVariant(req, &variant)

		if err := u.ProductVariantRepository.Update(ctx, tx, &variant); err != nil {
			return errkit.AddFuncName(err, "productvariantusecase.(*ProductVariantUsecaseImpl).Update")
		}
		options := make([]entity.ProductVariantOption, 0, len(variant.Options))
		for _, option := range variant.Options {
			options = append(options, entity.ProductVariantOption{VariantID: variant.ID, OptionName: option.OptionName, OptionValue: option.OptionValue})
		}
		if err := u.ProductVariantRepository.ReplaceOptions(ctx, tx, variant.ID, options); err != nil {
			return errkit.AddFuncName(err, "productvariantusecase.(*ProductVariantUsecaseImpl).Update")
		}
		return nil
	})
	if err != nil {
		return dto.ProductVariantResponse{}, errkit.AddFuncName(err, "productvariantusecase.(*ProductVariantUsecaseImpl).Update")
	}

	updated := entity.ProductVariant{}
	if err := u.ProductVariantRepository.FindByID(ctx, u.DB, &updated, req.ID); err != nil {
		return dto.ProductVariantResponse{}, errkit.AddFuncName(err, "productvariantusecase.(*ProductVariantUsecaseImpl).Update")
	}
	if err := u.attachFlash(ctx, &updated); err != nil {
		return dto.ProductVariantResponse{}, errkit.AddFuncName(err, "productvariantusecase.(*ProductVariantUsecaseImpl).Update")
	}

	u.indexProduct(ctx, updated.ProductID)

	res := dto.ProductVariantResponse{}
	converter.EntityProductVariantToDtoProductVariantResponse(updated, &res)
	return res, nil
}

func (u *ProductVariantUsecaseImpl) Delete(ctx context.Context, req dto.DeleteProductVariantRequest) error {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return errkit.AddFuncName(err, "productvariantusecase.(*ProductVariantUsecaseImpl).Delete")
	}

	variant := entity.ProductVariant{}
	err = u.ProductVariantRepository.FindByID(ctx, u.DB, &variant, req.ID)
	if err != nil {
		return errkit.AddFuncName(err, "productvariantusecase.(*ProductVariantUsecaseImpl).Delete")
	}

	err = u.ProductVariantRepository.Delete(ctx, u.DB, &variant)
	if err != nil {
		return errkit.AddFuncName(err, "productvariantusecase.(*ProductVariantUsecaseImpl).Delete")
	}

	u.indexProduct(ctx, variant.ProductID)
	return nil
}

func (u *ProductVariantUsecaseImpl) ListByProduct(ctx context.Context, req dto.ListProductVariantsRequest) (dto.ListProductVariantsResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.ListProductVariantsResponse{}, errkit.AddFuncName(err, "productvariantusecase.(*ProductVariantUsecaseImpl).ListByProduct")
	}

	product := entity.Product{}
	if err := u.ProductRepository.FindByID(ctx, u.DB, &product, req.ProductID); err != nil {
		return dto.ListProductVariantsResponse{}, errkit.AddFuncName(err, "productvariantusecase.(*ProductVariantUsecaseImpl).ListByProduct")
	}

	variantList := entity.ProductVariantList{}
	if err := u.ProductVariantRepository.FindByProductID(ctx, u.DB, &variantList, req.ProductID); err != nil {
		return dto.ListProductVariantsResponse{}, errkit.AddFuncName(err, "productvariantusecase.(*ProductVariantUsecaseImpl).ListByProduct")
	}
	if err := u.FlashSaleRepository.AttachActiveForVariants(ctx, u.DB, &variantList, time.Now()); err != nil {
		return dto.ListProductVariantsResponse{}, errkit.AddFuncName(err, "productvariantusecase.(*ProductVariantUsecaseImpl).ListByProduct")
	}

	items := make([]dto.ProductVariantResponse, 0, len(variantList))
	for _, variant := range variantList {
		res := dto.ProductVariantResponse{}
		converter.EntityProductVariantToDtoProductVariantResponse(variant, &res)
		items = append(items, res)
	}

	return dto.ListProductVariantsResponse{Items: items}, nil
}

func (u *ProductVariantUsecaseImpl) DecrementStock(ctx context.Context, req dto.DecrementVariantStockRequest) error {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return errkit.AddFuncName(err, "productvariantusecase.(*ProductVariantUsecaseImpl).DecrementStock")
	}

	err = u.DB.Transaction(func(tx *gorm.DB) error {
		if err := u.ProductVariantRepository.DecrementStock(ctx, tx, req.VariantID, req.Quantity); err != nil {
			return errkit.AddFuncName(err, "productvariantusecase.(*ProductVariantUsecaseImpl).DecrementStock")
		}
		return nil
	})
	if err != nil {
		return errkit.AddFuncName(err, "productvariantusecase.(*ProductVariantUsecaseImpl).DecrementStock")
	}
	return nil
}

func validateOptions(options []dto.VariantOption, caller string) error {
	seen := make(map[string]struct{}, len(options))
	for _, option := range options {
		if _, dup := seen[option.Name]; dup {
			err := errkit.SetMessage(errkit.SetCode(errors.New("duplicate variant option name"), http.StatusBadRequest), "duplicate variant option name")
			return errkit.AddFuncName(err, caller)
		}
		seen[option.Name] = struct{}{}
	}
	return nil
}

func (u *ProductVariantUsecaseImpl) attachFlash(ctx context.Context, variant *entity.ProductVariant) error {
	list := entity.ProductVariantList{*variant}
	if err := u.FlashSaleRepository.AttachActiveForVariants(ctx, u.DB, &list, time.Now()); err != nil {
		return errkit.AddFuncName(err, "productvariantusecase.(*ProductVariantUsecaseImpl).attachFlash")
	}
	*variant = list[0]
	return nil
}
