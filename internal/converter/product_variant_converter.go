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
	if req.Stock != nil {
		variant.Stock = *req.Stock
	}
	variant.Options = toVariantOptions(req.Options)
}

func EntityProductVariantToDtoProductVariantResponse(variant entity.ProductVariant, res *dto.ProductVariantResponse) {
	res.ID = variant.ID
	res.ProductID = variant.ProductID
	res.SKU = variant.SKU
	res.Price = variant.Price
	res.FlashSalePrice = variant.FlashSalePriceVal
	res.FlashEndsAt = variant.FlashSaleEndsAt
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
