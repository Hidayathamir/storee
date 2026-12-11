package converter

import (
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
)

func DtoCreateProductRequestToEntityProduct(req dto.CreateProductRequest, product *entity.Product) {
	product.Name = req.Name
	product.Slug = req.Slug
	product.Description = req.Description
	product.CategoryID = req.CategoryID
	if req.Status != "" {
		product.Status = req.Status
	}
}

func DtoUpdateProductRequestToEntityProduct(req dto.UpdateProductRequest, product *entity.Product) {
	product.Name = req.Name
	product.Slug = req.Slug
	product.Description = req.Description
	product.CategoryID = req.CategoryID
	if req.Status != "" {
		product.Status = req.Status
	}
}

func EntityProductToDtoProductResponse(product entity.Product, res *dto.ProductResponse) {
	res.ID = product.ID
	res.Name = product.Name
	res.Slug = product.Slug
	res.Description = product.Description
	res.CategoryID = product.CategoryID
	res.Status = product.Status
	// The reason price comes from the loaded variants is because the
	// display price is derived as the minimum variant price, never stored.
	if product.MinPrice != nil {
		res.Price = product.MinPrice
	} else if len(product.Variants) > 0 {
		min := product.Variants[0].Price
		for _, v := range product.Variants[1:] {
			if v.Price < min {
				min = v.Price
			}
		}
		res.Price = &min
	}
	if product.ReviewStats != nil {
		res.AverageRating = product.ReviewStats.AverageRating
		res.ReviewCount = product.ReviewStats.ReviewCount
	}
	// The reason preloaded variants ride the product response is because flash fields live on the variant rows loaded with the product.
	res.Variants = make([]dto.ProductVariantResponse, 0, len(product.Variants))
	for _, variant := range product.Variants {
		variantRes := dto.ProductVariantResponse{}
		EntityProductVariantToDtoProductVariantResponse(variant, &variantRes)
		res.Variants = append(res.Variants, variantRes)
	}
	res.Images = ProductImageURLs(product.Images)
	res.CreatedAt = product.CreatedAt
	res.UpdatedAt = product.UpdatedAt
}

func ProductImageURLs(images []entity.ProductImage) []string {
	urls := make([]string, 0, len(images))
	for _, image := range images {
		urls = append(urls, image.ImageURL)
	}
	return urls
}
