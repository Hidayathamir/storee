package converter

import (
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
)

func DtoCreateFlashSaleRequestToEntityFlashSale(req dto.CreateFlashSaleRequest, sale *entity.FlashSale) {
	sale.SellerID = req.Actor.OwnerID()
	sale.Name = req.Name
	sale.StartsAt = req.StartsAt
	sale.EndsAt = req.EndsAt
	sale.Variants = make([]entity.FlashSaleVariant, 0, len(req.Variants))
	for _, v := range req.Variants {
		sale.Variants = append(sale.Variants, entity.FlashSaleVariant{
			VariantID:  v.VariantID,
			FlashPrice: v.FlashPrice,
			FlashStock: v.FlashStock,
		})
	}
}

func DtoUpdateFlashSaleRequestToEntityFlashSale(req dto.UpdateFlashSaleRequest, sale *entity.FlashSale) {
	sale.Name = req.Name
	sale.StartsAt = req.StartsAt
	sale.EndsAt = req.EndsAt
}

func EntityFlashSaleVariantToDtoFlashSaleVariantResponse(link entity.FlashSaleVariant, res *dto.FlashSaleVariantResponse) {
	res.ID = link.ID
	res.FlashSaleID = link.FlashSaleID
	res.VariantID = link.VariantID
	res.FlashPrice = link.FlashPrice
	res.FlashStock = link.FlashStock
	res.FlashUsed = link.FlashUsed
	res.CreatedAt = link.CreatedAt
	res.UpdatedAt = link.UpdatedAt
}

func EntityFlashSaleToDtoFlashSaleResponse(sale entity.FlashSale, res *dto.FlashSaleResponse) {
	res.ID = sale.ID
	res.SellerID = sale.SellerID
	res.Name = sale.Name
	res.StartsAt = sale.StartsAt
	res.EndsAt = sale.EndsAt
	res.Variants = make([]dto.FlashSaleVariantResponse, 0, len(sale.Variants))
	for _, link := range sale.Variants {
		linkRes := dto.FlashSaleVariantResponse{}
		EntityFlashSaleVariantToDtoFlashSaleVariantResponse(link, &linkRes)
		res.Variants = append(res.Variants, linkRes)
	}
	res.CreatedAt = sale.CreatedAt
	res.UpdatedAt = sale.UpdatedAt
}
