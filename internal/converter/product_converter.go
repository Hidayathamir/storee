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
