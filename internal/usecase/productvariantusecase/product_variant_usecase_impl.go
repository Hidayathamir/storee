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
	if err := req.Actor.Authorize(product.SellerID); err != nil {
		return dto.ProductVariantResponse{}, errkit.AddFuncName(err, "productvariantusecase.(*ProductVariantUsecaseImpl).Create")
	}

	variant := entity.ProductVariant{}
	converter.DtoCreateProductVariantRequestToEntityProductVariant(req, &variant)

	err = u.DB.Transaction(func(tx *gorm.DB) error {
		if err := u.ProductVariantRepository.Create(ctx, tx, &variant); err != nil {
			return errkit.AddFuncName(err, "productvariantusecase.(*ProductVariantUsecaseImpl).Create")
		}
		if err := u.ProductChangedProducer.SendProductChanged(ctx, tx, &dto.ProductChangedEvent{ProductID: req.ProductID}); err != nil {
			return errkit.AddFuncName(err, "productvariantusecase.(*ProductVariantUsecaseImpl).Create")
		}
		return nil
	})
	if err != nil {
		return dto.ProductVariantResponse{}, errkit.AddFuncName(err, "productvariantusecase.(*ProductVariantUsecaseImpl).Create")
	}

	created := entity.ProductVariant{}
	if err := u.ProductVariantRepository.FindByID(ctx, u.DB, &created, variant.ID); err != nil {
		return dto.ProductVariantResponse{}, errkit.AddFuncName(err, "productvariantusecase.(*ProductVariantUsecaseImpl).Create")
	}
	if err := u.attachFlash(ctx, &created); err != nil {
		return dto.ProductVariantResponse{}, errkit.AddFuncName(err, "productvariantusecase.(*ProductVariantUsecaseImpl).Create")
	}

	res := dto.ProductVariantResponse{}
	converter.EntityProductVariantToDtoProductVariantResponse(created, &res)
	return res, nil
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
		product := entity.Product{}
		if err := u.ProductRepository.FindByID(ctx, tx, &product, variant.ProductID); err != nil {
			return errkit.AddFuncName(err, "productvariantusecase.(*ProductVariantUsecaseImpl).Update")
		}
		if err := req.Actor.Authorize(product.SellerID); err != nil {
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
		if err := u.ProductChangedProducer.SendProductChanged(ctx, tx, &dto.ProductChangedEvent{ProductID: variant.ProductID}); err != nil {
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
	product := entity.Product{}
	if err := u.ProductRepository.FindByID(ctx, u.DB, &product, variant.ProductID); err != nil {
		return errkit.AddFuncName(err, "productvariantusecase.(*ProductVariantUsecaseImpl).Delete")
	}
	if err := req.Actor.Authorize(product.SellerID); err != nil {
		return errkit.AddFuncName(err, "productvariantusecase.(*ProductVariantUsecaseImpl).Delete")
	}

	err = u.DB.Transaction(func(tx *gorm.DB) error {
		if err := u.ProductVariantRepository.Delete(ctx, tx, &variant); err != nil {
			return errkit.AddFuncName(err, "productvariantusecase.(*ProductVariantUsecaseImpl).Delete")
		}
		if err := u.ProductChangedProducer.SendProductChanged(ctx, tx, &dto.ProductChangedEvent{ProductID: variant.ProductID}); err != nil {
			return errkit.AddFuncName(err, "productvariantusecase.(*ProductVariantUsecaseImpl).Delete")
		}
		return nil
	})
	if err != nil {
		return errkit.AddFuncName(err, "productvariantusecase.(*ProductVariantUsecaseImpl).Delete")
	}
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
	if product.Status != entity.ProductStatusActive && !req.Actor.Manages(product.SellerID) {
		err := errkit.SetMessage(errkit.SetCode(errors.New("product not found"), http.StatusNotFound), "product not found")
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
