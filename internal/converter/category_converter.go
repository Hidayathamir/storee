package converter

import (
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
)

func DtoCreateCategoryRequestToEntityCategory(req dto.CreateCategoryRequest, category *entity.Category) {
	category.Name = req.Name
	category.Slug = req.Slug
	category.ParentID = req.ParentID
}

func DtoUpdateCategoryRequestToEntityCategory(req dto.UpdateCategoryRequest, category *entity.Category) {
	category.Name = req.Name
	category.Slug = req.Slug
	category.ParentID = req.ParentID
}

func EntityCategoryToDtoCategoryResponse(category entity.Category, res *dto.CategoryResponse) {
	res.ID = category.ID
	res.Name = category.Name
	res.Slug = category.Slug
	res.ParentID = category.ParentID
	res.CreatedAt = category.CreatedAt
	res.UpdatedAt = category.UpdatedAt
}
