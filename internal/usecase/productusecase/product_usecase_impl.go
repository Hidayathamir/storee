package productusecase

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/Hidayathamir/storee/internal/converter"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/constant/bucketname"
	"github.com/Hidayathamir/storee/pkg/constant/s3key"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/pagination"
	"github.com/Hidayathamir/storee/pkg/validatorkit"
	"gorm.io/gorm"
)

const (
	defaultListLimit = 20
	maxListLimit     = 100
	maxImageBytes    = 10 << 20
)

func (u *ProductUsecaseImpl) Create(ctx context.Context, req dto.CreateProductRequest) (dto.ProductResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.ProductResponse{}, errkit.AddFuncName(err, "productusecase.(*ProductUsecaseImpl).Create")
	}

	if len(req.Images) > dto.MaxProductImages {
		err = errkit.SetMessage(errkit.SetCode(errors.New("product images exceed limit"), http.StatusBadRequest), "product images exceed limit")
		return dto.ProductResponse{}, errkit.AddFuncName(err, "productusecase.(*ProductUsecaseImpl).Create")
	}

	if err := u.validateImageURLs(req.Images, "productusecase.(*ProductUsecaseImpl).Create"); err != nil {
		return dto.ProductResponse{}, err
	}

	err = u.ensureCategoryExists(ctx, req.CategoryID, "productusecase.(*ProductUsecaseImpl).Create")
	if err != nil {
		return dto.ProductResponse{}, err
	}

	product := entity.Product{Status: entity.ProductStatusDraft}
	converter.DtoCreateProductRequestToEntityProduct(req, &product)

	err = u.DB.Transaction(func(tx *gorm.DB) error {
		if err := u.hideOfBannedSeller(ctx, tx, product.SellerID, &product); err != nil {
			return errkit.AddFuncName(err, "productusecase.(*ProductUsecaseImpl).Create")
		}
		if err := u.ProductRepository.Create(ctx, tx, &product); err != nil {
			return errkit.AddFuncName(err, "productusecase.(*ProductUsecaseImpl).Create")
		}
		if err := u.ProductRepository.ReplaceImages(ctx, tx, product.ID, toProductImages(product.ID, req.Images)); err != nil {
			return errkit.AddFuncName(err, "productusecase.(*ProductUsecaseImpl).Create")
		}
		if err := u.ProductChangedProducer.SendProductChanged(ctx, tx, &dto.ProductChangedEvent{ProductID: product.ID}); err != nil {
			return errkit.AddFuncName(err, "productusecase.(*ProductUsecaseImpl).Create")
		}
		return nil
	})
	if err != nil {
		return dto.ProductResponse{}, errkit.AddFuncName(err, "productusecase.(*ProductUsecaseImpl).Create")
	}

	created := entity.Product{}
	if err := u.ProductRepository.FindByID(ctx, u.DB, &created, product.ID); err != nil {
		return dto.ProductResponse{}, errkit.AddFuncName(err, "productusecase.(*ProductUsecaseImpl).Create")
	}

	if err := u.attachSeller(ctx, &created, "productusecase.(*ProductUsecaseImpl).Create"); err != nil {
		return dto.ProductResponse{}, err
	}

	res := dto.ProductResponse{}
	converter.EntityProductToDtoProductResponse(created, &res)
	return res, nil
}

// hideOfBannedSeller changes the status active to banned when the seller is banned.
func (u *ProductUsecaseImpl) hideOfBannedSeller(ctx context.Context, tx *gorm.DB, sellerID *int64, product *entity.Product) error {
	if sellerID == nil || product.Status != entity.ProductStatusActive {
		return nil
	}
	banned := false
	if err := u.ProductRepository.LockSeller(ctx, tx, &banned, *sellerID); err != nil {
		return errkit.AddFuncName(err, "productusecase.(*ProductUsecaseImpl).hideOfBannedSeller")
	}
	if banned {
		product.Status = entity.ProductStatusBanned
	}
	return nil
}

func (u *ProductUsecaseImpl) Update(ctx context.Context, req dto.UpdateProductRequest) (dto.ProductResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.ProductResponse{}, errkit.AddFuncName(err, "productusecase.(*ProductUsecaseImpl).Update")
	}

	if len(req.Images) > dto.MaxProductImages {
		err = errkit.SetMessage(errkit.SetCode(errors.New("product images exceed limit"), http.StatusBadRequest), "product images exceed limit")
		return dto.ProductResponse{}, errkit.AddFuncName(err, "productusecase.(*ProductUsecaseImpl).Update")
	}

	if err := u.validateImageURLs(req.Images, "productusecase.(*ProductUsecaseImpl).Update"); err != nil {
		return dto.ProductResponse{}, err
	}

	err = u.ensureCategoryExists(ctx, req.CategoryID, "productusecase.(*ProductUsecaseImpl).Update")
	if err != nil {
		return dto.ProductResponse{}, err
	}

	peek := entity.Product{}
	if err := u.ProductRepository.FindByID(ctx, u.DB, &peek, req.ID); err != nil {
		return dto.ProductResponse{}, errkit.AddFuncName(err, "productusecase.(*ProductUsecaseImpl).Update")
	}

	err = u.DB.Transaction(func(tx *gorm.DB) error {
		// The reason the seller is locked before the product is because a ban locks them in the same order.
		product := entity.Product{Status: req.Status}
		if err := u.hideOfBannedSeller(ctx, tx, peek.SellerID, &product); err != nil {
			return errkit.AddFuncName(err, "productusecase.(*ProductUsecaseImpl).Update")
		}
		req.Status = product.Status
		product = entity.Product{}
		if err := u.ProductRepository.FindByIDForUpdate(ctx, tx, &product, req.ID); err != nil {
			return errkit.AddFuncName(err, "productusecase.(*ProductUsecaseImpl).Update")
		}
		if err := req.Actor.Authorize(product.SellerID); err != nil {
			return errkit.AddFuncName(err, "productusecase.(*ProductUsecaseImpl).Update")
		}

		// The reason a removed product keeps its status is because only an admin may put it back for sale.
		if product.Status == entity.ProductStatusRemoved {
			req.Status = entity.ProductStatusRemoved
		}

		converter.DtoUpdateProductRequestToEntityProduct(req, &product)

		if err := u.ProductRepository.Update(ctx, tx, &product); err != nil {
			return errkit.AddFuncName(err, "productusecase.(*ProductUsecaseImpl).Update")
		}

		if req.Images != nil {
			if err := u.ProductRepository.ReplaceImages(ctx, tx, product.ID, toProductImages(product.ID, req.Images)); err != nil {
				return errkit.AddFuncName(err, "productusecase.(*ProductUsecaseImpl).Update")
			}
		}
		if err := u.ProductChangedProducer.SendProductChanged(ctx, tx, &dto.ProductChangedEvent{ProductID: req.ID}); err != nil {
			return errkit.AddFuncName(err, "productusecase.(*ProductUsecaseImpl).Update")
		}
		return nil
	})
	if err != nil {
		return dto.ProductResponse{}, errkit.AddFuncName(err, "productusecase.(*ProductUsecaseImpl).Update")
	}

	updated := entity.Product{}
	if err := u.ProductRepository.FindByID(ctx, u.DB, &updated, req.ID); err != nil {
		return dto.ProductResponse{}, errkit.AddFuncName(err, "productusecase.(*ProductUsecaseImpl).Update")
	}

	if err := u.attachSeller(ctx, &updated, "productusecase.(*ProductUsecaseImpl).Update"); err != nil {
		return dto.ProductResponse{}, err
	}

	res := dto.ProductResponse{}
	converter.EntityProductToDtoProductResponse(updated, &res)
	return res, nil
}

func (u *ProductUsecaseImpl) Delete(ctx context.Context, req dto.DeleteProductRequest) error {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return errkit.AddFuncName(err, "productusecase.(*ProductUsecaseImpl).Delete")
	}

	err = u.DB.Transaction(func(tx *gorm.DB) error {
		product := entity.Product{}
		if err := u.ProductRepository.FindByID(ctx, tx, &product, req.ID); err != nil {
			return errkit.AddFuncName(err, "productusecase.(*ProductUsecaseImpl).Delete")
		}
		if err := req.Actor.Authorize(product.SellerID); err != nil {
			return errkit.AddFuncName(err, "productusecase.(*ProductUsecaseImpl).Delete")
		}
		if err := u.ProductVariantRepository.DeleteByProductID(ctx, tx, product.ID); err != nil {
			return errkit.AddFuncName(err, "productusecase.(*ProductUsecaseImpl).Delete")
		}
		if err := u.ProductRepository.Delete(ctx, tx, &product); err != nil {
			return errkit.AddFuncName(err, "productusecase.(*ProductUsecaseImpl).Delete")
		}
		if err := u.ProductChangedProducer.SendProductChanged(ctx, tx, &dto.ProductChangedEvent{ProductID: req.ID}); err != nil {
			return errkit.AddFuncName(err, "productusecase.(*ProductUsecaseImpl).Delete")
		}
		return nil
	})
	if err != nil {
		return errkit.AddFuncName(err, "productusecase.(*ProductUsecaseImpl).Delete")
	}
	return nil
}

func (u *ProductUsecaseImpl) GetByID(ctx context.Context, req dto.GetProductRequest) (dto.ProductResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.ProductResponse{}, errkit.AddFuncName(err, "productusecase.(*ProductUsecaseImpl).GetByID")
	}

	product := entity.Product{}
	err = u.ProductRepository.FindByID(ctx, u.DB, &product, req.ID)
	if err != nil {
		return dto.ProductResponse{}, errkit.AddFuncName(err, "productusecase.(*ProductUsecaseImpl).GetByID")
	}

	if product.Status != entity.ProductStatusActive && !req.Actor.Manages(product.SellerID) {
		err = errkit.SetMessage(errkit.SetCode(errors.New("product not found"), http.StatusNotFound), "product not found")
		return dto.ProductResponse{}, errkit.AddFuncName(err, "productusecase.(*ProductUsecaseImpl).GetByID")
	}

	variantList := entity.ProductVariantList(product.Variants)
	if err := u.FlashSaleRepository.AttachActiveForVariants(ctx, u.DB, &variantList, time.Now()); err != nil {
		return dto.ProductResponse{}, errkit.AddFuncName(err, "productusecase.(*ProductUsecaseImpl).GetByID")
	}
	product.Variants = []entity.ProductVariant(variantList)

	stats := entity.ProductReviewStats{}
	if err := u.ProductReviewRepository.FindStatsByProductID(ctx, u.DB, &stats, product.ID); err != nil {
		return dto.ProductResponse{}, errkit.AddFuncName(err, "productusecase.(*ProductUsecaseImpl).GetByID")
	}
	product.ReviewStats = &stats

	single := entity.ProductList{product}
	if err := u.ProductRepository.AttachSellers(ctx, u.DB, &single); err != nil {
		return dto.ProductResponse{}, errkit.AddFuncName(err, "productusecase.(*ProductUsecaseImpl).GetByID")
	}
	product = single[0]

	res := dto.ProductResponse{}
	converter.EntityProductToDtoProductResponse(product, &res)
	return res, nil
}

func (u *ProductUsecaseImpl) List(ctx context.Context, req dto.ListProductsRequest) (dto.ListProductsResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.ListProductsResponse{}, errkit.AddFuncName(err, "productusecase.(*ProductUsecaseImpl).List")
	}

	cursor, hasCursor, derr := pagination.Decode(req.Cursor)
	if derr != nil {
		derr = errkit.SetCode(derr, http.StatusBadRequest)
		return dto.ListProductsResponse{}, errkit.AddFuncName(derr, "productusecase.(*ProductUsecaseImpl).List")
	}

	limit := req.Limit
	if limit <= 0 {
		limit = defaultListLimit
	}
	if limit > maxListLimit {
		limit = maxListLimit
	}

	status := req.Status
	if !req.IsOwner {
		status = entity.ProductStatusActive
	}

	productList := entity.ProductList{}
	err = u.ProductRepository.FindPage(ctx, u.DB, &productList, req.CategoryID, req.SellerID, status, req.OnSale, cursor, hasCursor, limit+1)
	if err != nil {
		return dto.ListProductsResponse{}, errkit.AddFuncName(err, "productusecase.(*ProductUsecaseImpl).List")
	}

	hasMore := len(productList) > limit
	if hasMore {
		productList = productList[:limit]
	}

	if err := u.ProductReviewRepository.AttachReviewStats(ctx, u.DB, &productList); err != nil {
		return dto.ListProductsResponse{}, errkit.AddFuncName(err, "productusecase.(*ProductUsecaseImpl).List")
	}

	if err := u.FlashSaleRepository.AttachActiveForProducts(ctx, u.DB, &productList, time.Now()); err != nil {
		return dto.ListProductsResponse{}, errkit.AddFuncName(err, "productusecase.(*ProductUsecaseImpl).List")
	}

	if err := u.ProductRepository.AttachSellers(ctx, u.DB, &productList); err != nil {
		return dto.ListProductsResponse{}, errkit.AddFuncName(err, "productusecase.(*ProductUsecaseImpl).List")
	}

	items := make([]dto.ProductResponse, 0, len(productList))
	for _, product := range productList {
		res := dto.ProductResponse{}
		converter.EntityProductToDtoProductResponse(product, &res)
		items = append(items, res)
	}

	nextCursor := ""
	if hasMore && len(productList) > 0 {
		last := productList[len(productList)-1]
		nextCursor = pagination.Encode(pagination.Cursor{CreatedAt: last.CreatedAt, ID: last.ID})
	}

	return dto.ListProductsResponse{Items: items, NextCursor: nextCursor, HasMore: hasMore}, nil
}

func (u *ProductUsecaseImpl) UploadImage(ctx context.Context, req dto.UploadProductImageRequest) (dto.ProductResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.ProductResponse{}, errkit.AddFuncName(err, "productusecase.(*ProductUsecaseImpl).UploadImage")
	}

	if req.Size <= 0 || req.Size > maxImageBytes {
		err = errkit.SetMessage(errkit.SetCode(errors.New("image size out of range"), http.StatusBadRequest), "image size out of range")
		return dto.ProductResponse{}, errkit.AddFuncName(err, "productusecase.(*ProductUsecaseImpl).UploadImage")
	}

	if !strings.HasPrefix(strings.ToLower(req.ContentType), "image/") {
		err = errkit.SetMessage(errkit.SetCode(errors.New("image content type required"), http.StatusBadRequest), "image content type required")
		return dto.ProductResponse{}, errkit.AddFuncName(err, "productusecase.(*ProductUsecaseImpl).UploadImage")
	}

	filename := req.Filename
	if filename == "" {
		filename = "product-image"
	}

	existing := entity.Product{}
	if err := u.ProductRepository.FindByID(ctx, u.DB, &existing, req.ProductID); err != nil {
		return dto.ProductResponse{}, errkit.AddFuncName(err, "productusecase.(*ProductUsecaseImpl).UploadImage")
	}
	if err := req.Actor.Authorize(existing.SellerID); err != nil {
		return dto.ProductResponse{}, errkit.AddFuncName(err, "productusecase.(*ProductUsecaseImpl).UploadImage")
	}
	if len(existing.Images) >= dto.MaxProductImages {
		err = errkit.SetMessage(errkit.SetCode(errors.New("product images exceed limit"), http.StatusBadRequest), "product images exceed limit")
		return dto.ProductResponse{}, errkit.AddFuncName(err, "productusecase.(*ProductUsecaseImpl).UploadImage")
	}

	key := s3key.File("products/"+strconv.FormatInt(req.ProductID, 10), filename)

	url, err := u.ProductStorage.UploadFile(ctx, dto.S3UploadFileRequest{Key: key, Body: req.Body})
	if err != nil {
		return dto.ProductResponse{}, errkit.AddFuncName(err, "productusecase.(*ProductUsecaseImpl).UploadImage")
	}

	err = u.DB.Transaction(func(tx *gorm.DB) error {
		product := entity.Product{}
		if err := u.ProductRepository.FindByIDForUpdate(ctx, tx, &product, req.ProductID); err != nil {
			return errkit.AddFuncName(err, "productusecase.(*ProductUsecaseImpl).UploadImage")
		}

		current := entity.Product{}
		if err := u.ProductRepository.FindByID(ctx, tx, &current, req.ProductID); err != nil {
			return errkit.AddFuncName(err, "productusecase.(*ProductUsecaseImpl).UploadImage")
		}
		if len(current.Images) >= dto.MaxProductImages {
			err := errkit.SetMessage(errkit.SetCode(errors.New("product images exceed limit"), http.StatusBadRequest), "product images exceed limit")
			return errkit.AddFuncName(err, "productusecase.(*ProductUsecaseImpl).UploadImage")
		}

		images := append(current.Images, entity.ProductImage{ProductID: product.ID, ImageURL: url, Position: len(current.Images)})
		if err := u.ProductRepository.ReplaceImages(ctx, tx, product.ID, images); err != nil {
			return errkit.AddFuncName(err, "productusecase.(*ProductUsecaseImpl).UploadImage")
		}
		if err := u.ProductChangedProducer.SendProductChanged(ctx, tx, &dto.ProductChangedEvent{ProductID: req.ProductID}); err != nil {
			return errkit.AddFuncName(err, "productusecase.(*ProductUsecaseImpl).UploadImage")
		}
		return nil
	})
	if err != nil {
		return dto.ProductResponse{}, errkit.AddFuncName(err, "productusecase.(*ProductUsecaseImpl).UploadImage")
	}

	updated := entity.Product{}
	if err := u.ProductRepository.FindByID(ctx, u.DB, &updated, req.ProductID); err != nil {
		return dto.ProductResponse{}, errkit.AddFuncName(err, "productusecase.(*ProductUsecaseImpl).UploadImage")
	}

	if err := u.attachSeller(ctx, &updated, "productusecase.(*ProductUsecaseImpl).UploadImage"); err != nil {
		return dto.ProductResponse{}, err
	}

	res := dto.ProductResponse{}
	converter.EntityProductToDtoProductResponse(updated, &res)
	return res, nil
}

// DeleteImage removes one gallery image from a product the caller sells.
// The gallery row goes first; the stored object delete is best-effort after.
func (u *ProductUsecaseImpl) DeleteImage(ctx context.Context, req dto.DeleteProductImageRequest) (dto.ProductResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.ProductResponse{}, errkit.AddFuncName(err, "productusecase.(*ProductUsecaseImpl).DeleteImage")
	}

	if req.Selector == dto.DeleteProductImageByID && req.ImageID <= 0 {
		err = errkit.SetMessage(errkit.SetCode(errors.New("image_id required"), http.StatusBadRequest), "image_id required")
		return dto.ProductResponse{}, errkit.AddFuncName(err, "productusecase.(*ProductUsecaseImpl).DeleteImage")
	}
	if req.Selector == dto.DeleteProductImageByURL && req.ImageURL == "" {
		err = errkit.SetMessage(errkit.SetCode(errors.New("image_url required"), http.StatusBadRequest), "image_url required")
		return dto.ProductResponse{}, errkit.AddFuncName(err, "productusecase.(*ProductUsecaseImpl).DeleteImage")
	}

	var deletedURL string
	var freeKey string
	err = u.DB.Transaction(func(tx *gorm.DB) error {
		product := entity.Product{}
		if err := u.ProductRepository.FindByIDForUpdate(ctx, tx, &product, req.ProductID); err != nil {
			return errkit.AddFuncName(err, "productusecase.(*ProductUsecaseImpl).DeleteImage")
		}

		if err := req.Actor.Authorize(product.SellerID); err != nil {
			return errkit.AddFuncName(err, "productusecase.(*ProductUsecaseImpl).DeleteImage")
		}

		for _, image := range product.Images {
			if req.Selector == dto.DeleteProductImageByID && image.ID == req.ImageID {
				deletedURL = image.ImageURL
			}
			if req.Selector == dto.DeleteProductImageByURL && image.ImageURL == req.ImageURL {
				deletedURL = image.ImageURL
			}
		}

		if req.Selector == dto.DeleteProductImageByID {
			if err := u.ProductRepository.DeleteImageByID(ctx, tx, req.ImageID, req.ProductID); err != nil {
				return errkit.AddFuncName(err, "productusecase.(*ProductUsecaseImpl).DeleteImage")
			}
		} else {
			if err := u.ProductRepository.DeleteImageByURL(ctx, tx, req.ImageURL, req.ProductID); err != nil {
				return errkit.AddFuncName(err, "productusecase.(*ProductUsecaseImpl).DeleteImage")
			}
		}
		key := s3key.KeyFromFileURL(u.Config.GetAWSEndpoints(), deletedURL)
		// The reason the folder is checked is because a gallery accepts any URL, also one that points at another user's file.
		if s3key.InFolder(key, "products/"+strconv.FormatInt(req.ProductID, 10)) {
			var used bool
			if err := u.ProductRepository.IsImageKeyUsed(ctx, tx, &used, key); err != nil {
				return errkit.AddFuncName(err, "productusecase.(*ProductUsecaseImpl).DeleteImage")
			}
			if !used {
				freeKey = key
			}
		}
		if err := u.ProductChangedProducer.SendProductChanged(ctx, tx, &dto.ProductChangedEvent{ProductID: req.ProductID}); err != nil {
			return errkit.AddFuncName(err, "productusecase.(*ProductUsecaseImpl).DeleteImage")
		}
		return nil
	})
	if err != nil {
		return dto.ProductResponse{}, errkit.AddFuncName(err, "productusecase.(*ProductUsecaseImpl).DeleteImage")
	}

	// The reason the object delete runs after commit and never fails the
	// request is because the gallery row is the source of truth; an orphan
	// object is harmless next to a broken gallery.
	if freeKey != "" && u.ProductStorage != nil {
		if _, derr := u.ProductStorage.DeleteObject(ctx, dto.S3DeleteObjectRequest{Bucket: bucketname.File, Key: freeKey}); derr != nil {
			logkit.Logger.WithContext(ctx).WithError(derr).Warn("product image object delete failed")
		}
	}

	updated := entity.Product{}
	if err := u.ProductRepository.FindByID(ctx, u.DB, &updated, req.ProductID); err != nil {
		return dto.ProductResponse{}, errkit.AddFuncName(err, "productusecase.(*ProductUsecaseImpl).DeleteImage")
	}

	if err := u.attachSeller(ctx, &updated, "productusecase.(*ProductUsecaseImpl).DeleteImage"); err != nil {
		return dto.ProductResponse{}, err
	}

	res := dto.ProductResponse{}
	converter.EntityProductToDtoProductResponse(updated, &res)
	return res, nil
}

func (u *ProductUsecaseImpl) attachSeller(ctx context.Context, product *entity.Product, caller string) error {
	single := entity.ProductList{*product}
	if err := u.ProductRepository.AttachSellers(ctx, u.DB, &single); err != nil {
		return errkit.AddFuncName(err, caller)
	}
	*product = single[0]
	return nil
}

func (u *ProductUsecaseImpl) validateImageURLs(urls []string, caller string) error {
	for _, url := range urls {
		if !strings.HasPrefix(url, "http://") && !strings.HasPrefix(url, "https://") {
			err := errkit.SetMessage(errkit.SetCode(errors.New("product image url invalid"), http.StatusBadRequest), "product image url invalid")
			return errkit.AddFuncName(err, caller)
		}
	}
	return nil
}

func (u *ProductUsecaseImpl) ensureCategoryExists(ctx context.Context, categoryID int64, caller string) error {
	category := entity.Category{}
	err := u.CategoryRepository.FindByID(ctx, u.DB, &category, categoryID)
	if err != nil {
		return errkit.AddFuncName(err, caller)
	}
	return nil
}

func toProductImages(productID int64, urls []string) []entity.ProductImage {
	images := make([]entity.ProductImage, 0, len(urls))
	for i, url := range urls {
		images = append(images, entity.ProductImage{ProductID: productID, ImageURL: url, Position: i})
	}
	return images
}
