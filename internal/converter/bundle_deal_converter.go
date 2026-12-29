package converter

import (
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
)

// EntityBundleDealToDtoBundleDealResponse shows the products of the deal that are in products.
func EntityBundleDealToDtoBundleDealResponse(deal entity.BundleDeal, products map[int64]entity.Product, res *dto.BundleDealResponse) {
	res.ID = deal.ID
	res.Name = deal.Name
	res.MinQuantity = deal.MinQuantity
	res.Percent = deal.Percent
	res.StartsAt = deal.StartsAt
	res.EndsAt = deal.EndsAt
	res.Products = make([]dto.ProductResponse, 0, len(deal.Products))
	for _, id := range deal.ProductIDs() {
		product, ok := products[id]
		if !ok {
			continue
		}
		productRes := dto.ProductResponse{}
		EntityProductToDtoProductResponse(product, &productRes)
		res.Products = append(res.Products, productRes)
	}
}
