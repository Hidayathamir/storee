package converter

import (
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
)

func DtoCreateProductRequestToEntityProduct(req dto.CreateProductRequest, product *entity.Product) {
	if req.SellerID != 0 {
		sellerID := req.SellerID
		product.SellerID = &sellerID
	}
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
	res.SellerID = product.SellerID
	if product.Seller != nil {
		seller := dto.SellerProfile{
			ID:        product.Seller.ID,
			Username:  product.Seller.Username,
			Name:      product.Seller.Name,
			AvatarURL: product.Seller.AvatarURL,
		}
		res.Seller = &seller
	}
	res.Name = product.Name
	res.Slug = product.Slug
	res.Description = product.Description
	res.CategoryID = product.CategoryID
	res.Status = product.Status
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
