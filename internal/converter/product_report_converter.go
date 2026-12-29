package converter

import (
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
)

func EntityProductReportToDtoProductReportResponse(report entity.ProductReport, res *dto.ProductReportResponse) {
	res.ID = report.ID
	res.ProductID = report.ProductID
	res.Reason = report.Reason
	res.Note = report.Note
	res.ResolvedAt = report.ResolvedAt
	res.CreatedAt = report.CreatedAt
	if report.Reporter != nil {
		res.Reporter = dto.SellerProfile{ID: report.Reporter.ID, Username: report.Reporter.Username, Name: report.Reporter.Name}
	}
	product := report.Product
	if product == nil {
		return
	}
	res.ProductName = product.Name
	res.ProductStatus = product.Status
	if product.DeletedAt.Valid {
		res.ProductStatus = "deleted"
	}
	if len(product.Images) > 0 {
		res.ProductImageURL = product.Images[0].ImageURL
	}
	if product.Seller != nil {
		res.Seller = &dto.SellerProfile{ID: product.Seller.ID, Username: product.Seller.Username, Name: product.Seller.Name}
	}
}
