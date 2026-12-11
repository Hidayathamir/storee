package converter

import (
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
)

func DtoCreateProductVariantRequestToEntityProductVariant(req dto.CreateProductVariantRequest, variant *entity.ProductVariant) {
	variant.ProductID = req.ProductID
	variant.SKU = req.SKU
	variant.Price = req.Price
	variant.Stock = req.Stock
	variant.Options = toVariantOptions(req.Options)
}

func DtoUpdateProductVariantRequestToEntityProductVariant(req dto.UpdateProductVariantRequest, variant *entity.ProductVariant) {
	variant.SKU = req.SKU
	variant.Price = req.Price
	variant.Stock = req.Stock
	// The reason options are replaced on update is because an omitted
	// options field must clear the old combinations instead of keeping
	// stale values beside new ones.
	variant.Options = toVariantOptions(req.Options)
}

func EntityProductVariantToDtoProductVariantResponse(variant entity.ProductVariant, res *dto.ProductVariantResponse) {
	res.ID = variant.ID
	res.ProductID = variant.ProductID
	res.SKU = variant.SKU
	res.Price = variant.Price
	// The reason the flash fields copy through even when no sale is
	// active is because the client must tell "no promo" from "promo
	// sold out" without a second request.
	res.FlashSalePrice = variant.FlashSalePriceVal
	if variant.FlashSaleAvailable != nil {
		res.FlashAvailable = *variant.FlashSaleAvailable
	}
	res.Stock = variant.Stock
	res.Options = variantOptions(variant.Options)
	res.CreatedAt = variant.CreatedAt
	res.UpdatedAt = variant.UpdatedAt
}

func toVariantOptions(options []dto.VariantOption) []entity.ProductVariantOption {
	out := make([]entity.ProductVariantOption, 0, len(options))
	for _, option := range options {
		out = append(out, entity.ProductVariantOption{OptionName: option.Name, OptionValue: option.Value})
	}
	return out
}

func variantOptions(options []entity.ProductVariantOption) []dto.VariantOption {
	out := make([]dto.VariantOption, 0, len(options))
	for _, option := range options {
		out = append(out, dto.VariantOption{Name: option.OptionName, Value: option.OptionValue})
	}
	return out
}
