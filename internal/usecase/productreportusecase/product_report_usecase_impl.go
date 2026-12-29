package productreportusecase

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/Hidayathamir/storee/internal/converter"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/ctx/ctxtx"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/validatorkit"
	"gorm.io/gorm"
)

const defaultListLimit = 20

func (u *ProductReportUsecaseImpl) Create(ctx context.Context, req dto.CreateProductReportRequest) error {
	const site = "productreportusecase.(*ProductReportUsecaseImpl).Create"
	req.Note = strings.TrimSpace(req.Note)
	if err := validatorkit.Validate.Struct(&req); err != nil {
		return errkit.AddFuncName(errkit.SetCode(err, http.StatusBadRequest), site)
	}
	product := entity.Product{}
	if err := u.ProductRepository.FindByID(ctx, u.DB, &product, req.ProductID); err != nil {
		return errkit.AddFuncName(err, site)
	}
	if product.SellerID != nil && *product.SellerID == req.UserID {
		return errkit.AddFuncName(failure(http.StatusBadRequest, "this is your own product"), site)
	}
	if product.Status != entity.ProductStatusActive {
		return errkit.AddFuncName(failure(http.StatusNotFound, "product not found"), site)
	}
	report := entity.ProductReport{ProductID: req.ProductID, ReporterID: req.UserID, Reason: req.Reason, Note: req.Note}
	if err := u.ProductReportRepository.Create(ctx, u.DB, &report); err != nil {
		return errkit.AddFuncName(err, site)
	}
	return nil
}

func (u *ProductReportUsecaseImpl) List(ctx context.Context, req dto.ListProductReportsRequest) (dto.ListProductReportsResponse, error) {
	const site = "productreportusecase.(*ProductReportUsecaseImpl).List"
	if err := validatorkit.Validate.Struct(&req); err != nil {
		return dto.ListProductReportsResponse{}, errkit.AddFuncName(errkit.SetCode(err, http.StatusBadRequest), site)
	}
	limit := req.Limit
	if limit == 0 {
		limit = defaultListLimit
	}
	reports := entity.ProductReportList{}
	if err := u.ProductReportRepository.FindPage(ctx, u.DB, &reports, req.Resolved, req.BeforeID, limit+1); err != nil {
		return dto.ListProductReportsResponse{}, errkit.AddFuncName(err, site)
	}
	res := dto.ListProductReportsResponse{HasMore: len(reports) > limit}
	res.Items = make([]dto.ProductReportResponse, min(limit, len(reports)))
	for i := range res.Items {
		converter.EntityProductReportToDtoProductReportResponse(reports[i], &res.Items[i])
	}
	return res, nil
}

// Resolve closes a report and leaves the product for sale.
func (u *ProductReportUsecaseImpl) Resolve(ctx context.Context, req dto.ResolveProductReportRequest) error {
	const site = "productreportusecase.(*ProductReportUsecaseImpl).Resolve"
	if err := validatorkit.Validate.Struct(&req); err != nil {
		return errkit.AddFuncName(errkit.SetCode(err, http.StatusBadRequest), site)
	}
	if err := u.ProductReportRepository.Resolve(ctx, u.DB, req.ID, req.AdminID); err != nil {
		return errkit.AddFuncName(err, site)
	}
	return nil
}

// RemoveProduct takes a product down, closes all reports about it, and tells the seller.
func (u *ProductReportUsecaseImpl) RemoveProduct(ctx context.Context, req dto.RemoveProductRequest) error {
	const site = "productreportusecase.(*ProductReportUsecaseImpl).RemoveProduct"
	req.Reason = strings.TrimSpace(req.Reason)
	if err := validatorkit.Validate.Struct(&req); err != nil {
		return errkit.AddFuncName(errkit.SetCode(err, http.StatusBadRequest), site)
	}
	txCtx := ctx
	err := u.DB.Transaction(func(tx *gorm.DB) error {
		txCtx = ctxtx.WithTx(ctx, tx)
		product := entity.Product{}
		if err := u.ProductRepository.FindByIDForUpdate(ctx, tx, &product, req.ProductID); err != nil {
			return errkit.AddFuncName(err, site)
		}
		if product.Status == entity.ProductStatusRemoved {
			return errkit.AddFuncName(failure(http.StatusConflict, "this product is already removed"), site)
		}
		if err := u.ProductRepository.SetStatus(ctx, tx, product.ID, entity.ProductStatusRemoved, req.Reason); err != nil {
			return errkit.AddFuncName(err, site)
		}
		if err := u.ProductReportRepository.ResolveOfProduct(ctx, tx, product.ID, req.AdminID); err != nil {
			return errkit.AddFuncName(err, site)
		}
		if err := u.ProductChangedProducer.SendProductChanged(ctx, tx, &dto.ProductChangedEvent{ProductID: product.ID}); err != nil {
			return errkit.AddFuncName(err, site)
		}
		if product.SellerID == nil {
			return nil
		}
		event := dto.ProductRemovedEvent{UserID: *product.SellerID, ProductID: product.ID, ProductName: product.Name, Reason: req.Reason}
		if err := u.NotificationUsecase.RecordProductRemoved(txCtx, event); err != nil {
			return errkit.AddFuncName(err, site)
		}
		return nil
	})
	if err != nil {
		return errkit.AddFuncName(err, site)
	}
	ctxtx.RunAfterCommitHooks(txCtx)
	return nil
}

// RestoreProduct puts a removed product back for sale. A draft stays a draft, and the
// product stays hidden while its seller is banned.
func (u *ProductReportUsecaseImpl) RestoreProduct(ctx context.Context, req dto.RestoreProductRequest) error {
	const site = "productreportusecase.(*ProductReportUsecaseImpl).RestoreProduct"
	if err := validatorkit.Validate.Struct(&req); err != nil {
		return errkit.AddFuncName(errkit.SetCode(err, http.StatusBadRequest), site)
	}
	peek := entity.Product{}
	if err := u.ProductRepository.FindByID(ctx, u.DB, &peek, req.ProductID); err != nil {
		return errkit.AddFuncName(err, site)
	}
	err := u.DB.Transaction(func(tx *gorm.DB) error {
		// The reason the seller is locked before the product is because a ban locks them in the same order.
		banned := false
		if peek.SellerID != nil {
			if err := u.ProductRepository.LockSeller(ctx, tx, &banned, *peek.SellerID); err != nil {
				return errkit.AddFuncName(err, site)
			}
		}
		product := entity.Product{}
		if err := u.ProductRepository.FindByIDForUpdate(ctx, tx, &product, req.ProductID); err != nil {
			return errkit.AddFuncName(err, site)
		}
		if product.Status != entity.ProductStatusRemoved {
			return errkit.AddFuncName(failure(http.StatusConflict, "this product is not removed"), site)
		}
		status := entity.ProductStatusActive
		switch {
		case product.RemovedDraft:
			status = entity.ProductStatusDraft
		case banned:
			status = entity.ProductStatusBanned
		}
		if err := u.ProductRepository.SetStatus(ctx, tx, product.ID, status, ""); err != nil {
			return errkit.AddFuncName(err, site)
		}
		if err := u.ProductChangedProducer.SendProductChanged(ctx, tx, &dto.ProductChangedEvent{ProductID: product.ID}); err != nil {
			return errkit.AddFuncName(err, site)
		}
		return nil
	})
	if err != nil {
		return errkit.AddFuncName(err, site)
	}
	return nil
}

func failure(code int, message string) error {
	return errkit.SetMessage(errkit.SetCode(errors.New(message), code), message)
}
