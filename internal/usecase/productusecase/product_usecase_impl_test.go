package productusecase_test

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/pagination"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func validCreateProductRequest() dto.CreateProductRequest {
	return dto.CreateProductRequest{
		SellerID:    1,
		Name:        "Phone X",
		Slug:        "phone-x",
		Description: "A phone",
		CategoryID:  3,
	}
}

func TestProductUsecaseImpl_Create_DraftDefault(t *testing.T) {
	f := newProductUsecase(t)
	stubCategoryFound(f)
	stubBeginCommit(f)

	f.Product.CreateFunc = func(ctx context.Context, db *gorm.DB, product *entity.Product) error {
		product.ID = 42
		require.Equal(t, entity.ProductStatusDraft, product.Status)
		require.Equal(t, "Phone X", product.Name)
		return nil
	}
	f.Product.ReplaceImagesFunc = func(ctx context.Context, db *gorm.DB, productID int64, images []entity.ProductImage) error {
		require.Equal(t, int64(42), productID)
		require.Empty(t, images)
		return nil
	}
	f.Product.FindByIDFunc = func(ctx context.Context, db *gorm.DB, product *entity.Product, id int64) error {
		require.Equal(t, int64(42), id)
		product.ID = 42
		product.Name = "Phone X"
		product.Slug = "phone-x"
		product.CategoryID = 3
		product.Status = entity.ProductStatusDraft
		return nil
	}

	res, err := f.Usecase.Create(context.Background(), validCreateProductRequest())

	require.NoError(t, err)
	require.Equal(t, int64(42), res.ID)
	require.Equal(t, entity.ProductStatusDraft, res.Status)
	require.Empty(t, res.Images)
}

func TestProductUsecaseImpl_Create_ActiveWithImages(t *testing.T) {
	f := newProductUsecase(t)
	stubCategoryFound(f)
	stubBeginCommit(f)

	req := validCreateProductRequest()
	req.Status = entity.ProductStatusActive
	req.Images = []string{"http://cdn/a.jpg", "http://cdn/b.jpg"}

	f.Product.CreateFunc = func(ctx context.Context, db *gorm.DB, product *entity.Product) error {
		product.ID = 7
		require.Equal(t, entity.ProductStatusActive, product.Status)
		return nil
	}
	f.Product.ReplaceImagesFunc = func(ctx context.Context, db *gorm.DB, productID int64, images []entity.ProductImage) error {
		require.Len(t, images, 2)
		require.Equal(t, "http://cdn/a.jpg", images[0].ImageURL)
		require.Equal(t, 0, images[0].Position)
		require.Equal(t, 1, images[1].Position)
		return nil
	}
	f.Product.FindByIDFunc = func(ctx context.Context, db *gorm.DB, product *entity.Product, id int64) error {
		product.ID = 7
		product.Status = entity.ProductStatusActive
		product.Images = []entity.ProductImage{
			{ProductID: 7, ImageURL: "http://cdn/a.jpg", Position: 0},
			{ProductID: 7, ImageURL: "http://cdn/b.jpg", Position: 1},
		}
		return nil
	}

	res, err := f.Usecase.Create(context.Background(), req)

	require.NoError(t, err)
	require.Equal(t, entity.ProductStatusActive, res.Status)
	require.Equal(t, []string{"http://cdn/a.jpg", "http://cdn/b.jpg"}, res.Images)
}

func TestProductUsecaseImpl_Create_Fail_UnknownCategory(t *testing.T) {
	f := newProductUsecase(t)
	f.Category.FindByIDFunc = func(ctx context.Context, db *gorm.DB, category *entity.Category, id int64) error {
		return assert.AnError
	}

	res, err := f.Usecase.Create(context.Background(), validCreateProductRequest())

	require.Error(t, err)
	require.Empty(t, res)
}

func TestProductUsecaseImpl_Create_Fail_TooManyImages(t *testing.T) {
	f := newProductUsecase(t)
	req := validCreateProductRequest()
	req.Images = []string{"1", "2", "3", "4", "5", "6"}

	_, err := f.Usecase.Create(context.Background(), req)

	require.Error(t, err)
	require.Equal(t, http.StatusBadRequest, errkit.GetHTTPError(err).HTTPCode)
}

func TestProductUsecaseImpl_Create_Fail_Validation(t *testing.T) {
	f := newProductUsecase(t)
	req := validCreateProductRequest()
	req.Name = ""

	_, err := f.Usecase.Create(context.Background(), req)

	require.Error(t, err)
	require.Equal(t, http.StatusBadRequest, errkit.GetHTTPError(err).HTTPCode)
}

func TestProductUsecaseImpl_Update_KeepsStatusWhenOmitted(t *testing.T) {
	f := newProductUsecase(t)
	stubCategoryFound(f)
	stubBeginCommit(f)

	f.Product.FindByIDForUpdateFunc = func(ctx context.Context, db *gorm.DB, product *entity.Product, id int64) error {
		require.Equal(t, int64(9), id)
		product.ID = 9
		product.Status = entity.ProductStatusActive
		product.Slug = "old"
		return nil
	}
	f.Product.UpdateFunc = func(ctx context.Context, db *gorm.DB, product *entity.Product) error {
		require.Equal(t, entity.ProductStatusActive, product.Status)
		require.Equal(t, "new-slug", product.Slug)
		return nil
	}
	f.Product.FindByIDFunc = func(ctx context.Context, db *gorm.DB, product *entity.Product, id int64) error {
		product.ID = 9
		product.Slug = "new-slug"
		product.Status = entity.ProductStatusActive
		return nil
	}

	res, err := f.Usecase.Update(context.Background(), dto.UpdateProductRequest{
		Actor: dto.Actor{UserID: 1, IsAdmin: true},
		ID:    9, Name: "Phone X2", Slug: "new-slug", CategoryID: 3,
	})

	require.NoError(t, err)
	require.Equal(t, "new-slug", res.Slug)
	require.Equal(t, entity.ProductStatusActive, res.Status)
}

func TestProductUsecaseImpl_Update_ReplacesImagesOnlyWhenProvided(t *testing.T) {
	f := newProductUsecase(t)
	stubCategoryFound(f)
	stubBeginCommit(f)

	replaceCalled := false
	f.Product.FindByIDForUpdateFunc = func(ctx context.Context, db *gorm.DB, product *entity.Product, id int64) error {
		product.ID = 9
		product.Status = entity.ProductStatusDraft
		return nil
	}
	f.Product.UpdateFunc = func(ctx context.Context, db *gorm.DB, product *entity.Product) error { return nil }
	f.Product.ReplaceImagesFunc = func(ctx context.Context, db *gorm.DB, productID int64, images []entity.ProductImage) error {
		replaceCalled = true
		return nil
	}
	f.Product.FindByIDFunc = func(ctx context.Context, db *gorm.DB, product *entity.Product, id int64) error {
		product.ID = 9
		product.Status = entity.ProductStatusDraft
		product.Images = []entity.ProductImage{{ProductID: 9, ImageURL: "http://cdn/old.jpg"}}
		return nil
	}

	res, err := f.Usecase.Update(context.Background(), dto.UpdateProductRequest{
		Actor: dto.Actor{UserID: 1, IsAdmin: true},
		ID:    9, Name: "Phone X", Slug: "phone-x", CategoryID: 3,
	})

	require.NoError(t, err)
	require.False(t, replaceCalled)
	require.Equal(t, []string{"http://cdn/old.jpg"}, res.Images)
}

func TestProductUsecaseImpl_Delete_Success(t *testing.T) {
	f := newProductUsecase(t)
	stubBeginCommit(f)

	f.Product.FindByIDFunc = func(ctx context.Context, db *gorm.DB, product *entity.Product, id int64) error {
		product.ID = id
		return nil
	}
	f.Variant.DeleteByProductIDFunc = func(ctx context.Context, db *gorm.DB, productID int64) error {
		require.Equal(t, int64(5), productID)
		return nil
	}
	f.Product.DeleteFunc = func(ctx context.Context, db *gorm.DB, product *entity.Product) error {
		require.Equal(t, int64(5), product.ID)
		return nil
	}

	err := f.Usecase.Delete(context.Background(), dto.DeleteProductRequest{Actor: dto.Actor{UserID: 1, IsAdmin: true}, ID: 5})
	require.NoError(t, err)
}

func TestProductUsecaseImpl_GetByID_GuestDraftHidden(t *testing.T) {
	f := newProductUsecase(t)
	f.Product.FindByIDFunc = func(ctx context.Context, db *gorm.DB, product *entity.Product, id int64) error {
		product.ID = id
		product.Status = entity.ProductStatusDraft
		return nil
	}

	_, err := f.Usecase.GetByID(context.Background(), dto.GetProductRequest{ID: 5})

	require.Error(t, err)
	require.Equal(t, http.StatusNotFound, errkit.GetHTTPError(err).HTTPCode)
}

func TestProductUsecaseImpl_GetByID_PriceIsMinVariantPrice(t *testing.T) {
	f := newProductUsecase(t)
	product := entity.Product{
		ID: 5, Name: "Phone X", Status: entity.ProductStatusActive,
		Variants: []entity.ProductVariant{
			{ID: 1, ProductID: 5, Price: 15000},
			{ID: 2, ProductID: 5, Price: 9000},
		},
	}
	f.Product.FindByIDFunc = func(ctx context.Context, db *gorm.DB, p *entity.Product, id int64) error {
		*p = product
		return nil
	}
	res, err := f.Usecase.GetByID(context.Background(), dto.GetProductRequest{ID: 5})

	require.NoError(t, err)
	require.NotNil(t, res.Price)
	require.Equal(t, int64(9000), *res.Price)
}

func TestProductUsecaseImpl_GetByID_OwnerDraftVisible(t *testing.T) {
	f := newProductUsecase(t)
	f.Product.FindByIDFunc = func(ctx context.Context, db *gorm.DB, product *entity.Product, id int64) error {
		product.ID = id
		product.Status = entity.ProductStatusDraft
		product.Name = "Phone X"
		return nil
	}

	res, err := f.Usecase.GetByID(context.Background(), dto.GetProductRequest{ID: 5, Actor: dto.Actor{UserID: 1, IsAdmin: true}})

	require.NoError(t, err)
	require.Equal(t, "Phone X", res.Name)
}

func TestProductUsecaseImpl_List_GuestForcedActive(t *testing.T) {
	f := newProductUsecase(t)
	f.Product.FindPageFunc = func(ctx context.Context, db *gorm.DB, productList *entity.ProductList, categoryID *int64, sellerID *int64, status string, onSale bool, cursor pagination.Cursor, hasCursor bool, limit int) error {
		require.Equal(t, entity.ProductStatusActive, status)
		require.True(t, hasCursor)
		require.Equal(t, int64(11), cursor.ID)
		require.Equal(t, 21, limit)
		*productList = entity.ProductList{
			{ID: 12, Name: "B", Status: entity.ProductStatusActive},
		}
		return nil
	}

	cursor := pagination.Encode(pagination.Cursor{ID: 11})
	res, err := f.Usecase.List(context.Background(), dto.ListProductsRequest{
		Status: entity.ProductStatusDraft, Cursor: cursor, Limit: 20, IsOwner: false,
	})

	require.NoError(t, err)
	require.Len(t, res.Items, 1)
	require.False(t, res.HasMore)
	require.Equal(t, "", res.NextCursor)
}

func TestProductUsecaseImpl_List_OwnerStatusFilterAndNextCursor(t *testing.T) {
	f := newProductUsecase(t)
	f.Product.FindPageFunc = func(ctx context.Context, db *gorm.DB, productList *entity.ProductList, categoryID *int64, sellerID *int64, status string, onSale bool, cursor pagination.Cursor, hasCursor bool, limit int) error {
		require.Equal(t, entity.ProductStatusDraft, status)
		require.Equal(t, 3, limit)
		categoryIDValue := int64(3)
		_ = categoryIDValue
		require.NotNil(t, categoryID)
		require.Equal(t, int64(3), *categoryID)
		*productList = entity.ProductList{
			{ID: 3, Name: "C", Status: entity.ProductStatusDraft},
			{ID: 2, Name: "B", Status: entity.ProductStatusDraft},
			{ID: 1, Name: "A", Status: entity.ProductStatusDraft},
		}
		return nil
	}

	categoryID := int64(3)
	res, err := f.Usecase.List(context.Background(), dto.ListProductsRequest{
		CategoryID: &categoryID, Status: entity.ProductStatusDraft, Limit: 2, IsOwner: true,
	})

	require.NoError(t, err)
	require.Len(t, res.Items, 2)
	require.True(t, res.HasMore)
	require.NotEmpty(t, res.NextCursor)

	decoded, ok, derr := pagination.Decode(res.NextCursor)
	require.NoError(t, derr)
	require.True(t, ok)
	require.Equal(t, int64(2), decoded.ID)
}

func TestProductUsecaseImpl_List_Fail_InvalidCursor(t *testing.T) {
	f := newProductUsecase(t)

	_, err := f.Usecase.List(context.Background(), dto.ListProductsRequest{Cursor: "not-a-cursor"})

	require.Error(t, err)
	require.Equal(t, http.StatusBadRequest, errkit.GetHTTPError(err).HTTPCode)
}

func TestProductUsecaseImpl_UploadImage_Success(t *testing.T) {
	f := newProductUsecase(t)
	stubBeginCommit(f)

	uploadedURL := ""
	f.S3.UploadFileFunc = func(ctx context.Context, req dto.S3UploadFileRequest) (string, error) {
		require.True(t, strings.HasPrefix(req.Key, "products/9/"))
		require.True(t, strings.HasSuffix(req.Key, "photo.jpg"))
		require.NotNil(t, req.Body)
		uploadedURL = "http://127.0.0.1:9100/image/" + req.Key
		return uploadedURL, nil
	}
	f.Product.FindByIDForUpdateFunc = func(ctx context.Context, db *gorm.DB, product *entity.Product, id int64) error {
		product.ID = id
		return nil
	}
	loads := 0
	f.Product.FindByIDFunc = func(ctx context.Context, db *gorm.DB, product *entity.Product, id int64) error {
		product.ID = id
		loads++
		if loads >= 3 {
			product.Images = []entity.ProductImage{
				{ProductID: id, ImageURL: "http://cdn/old.jpg", Position: 0},
				{ProductID: id, ImageURL: uploadedURL, Position: 1},
			}
		} else {
			product.Images = []entity.ProductImage{{ProductID: id, ImageURL: "http://cdn/old.jpg", Position: 0}}
		}
		return nil
	}
	f.Product.ReplaceImagesFunc = func(ctx context.Context, db *gorm.DB, productID int64, images []entity.ProductImage) error {
		require.Len(t, images, 2)
		require.Equal(t, uploadedURL, images[1].ImageURL)
		require.Equal(t, 1, images[1].Position)
		return nil
	}

	res, err := f.Usecase.UploadImage(context.Background(), dto.UploadProductImageRequest{
		Actor:     dto.Actor{UserID: 1, IsAdmin: true},
		ProductID: 9, Filename: "photo.jpg", ContentType: "image/jpeg", Size: 12, Body: bodyReader("fake-image!!"),
	})

	require.NoError(t, err)
	require.Contains(t, res.Images, uploadedURL)
}

func TestProductUsecaseImpl_UploadImage_Fail_NotImage(t *testing.T) {
	f := newProductUsecase(t)

	_, err := f.Usecase.UploadImage(context.Background(), dto.UploadProductImageRequest{
		Actor:     dto.Actor{UserID: 1, IsAdmin: true},
		ProductID: 9, Filename: "x.txt", ContentType: "text/plain", Size: 3, Body: bodyReader("abc"),
	})

	require.Error(t, err)
	require.Equal(t, http.StatusBadRequest, errkit.GetHTTPError(err).HTTPCode)
}

func TestProductUsecaseImpl_UploadImage_Fail_TooLarge(t *testing.T) {
	f := newProductUsecase(t)

	_, err := f.Usecase.UploadImage(context.Background(), dto.UploadProductImageRequest{
		Actor:     dto.Actor{UserID: 1, IsAdmin: true},
		ProductID: 9, Filename: "big.jpg", ContentType: "image/jpeg", Size: 11 << 20, Body: bodyReader("abc"),
	})

	require.Error(t, err)
	require.Equal(t, http.StatusBadRequest, errkit.GetHTTPError(err).HTTPCode)
}

func TestProductUsecaseImpl_Create_Fail_InvalidImageURL(t *testing.T) {
	f := newProductUsecase(t)
	req := validCreateProductRequest()
	req.Images = []string{"../etc/passwd"}

	_, err := f.Usecase.Create(context.Background(), req)

	require.Error(t, err)
	require.Equal(t, http.StatusBadRequest, errkit.GetHTTPError(err).HTTPCode)
}

func TestProductUsecaseImpl_UploadImage_Fail_ProductFull(t *testing.T) {
	f := newProductUsecase(t)

	f.S3.UploadFileFunc = func(ctx context.Context, req dto.S3UploadFileRequest) (string, error) {
		return "http://cdn/new.jpg", nil
	}
	f.Product.FindByIDForUpdateFunc = func(ctx context.Context, db *gorm.DB, product *entity.Product, id int64) error {
		product.ID = id
		return nil
	}
	f.Product.FindByIDFunc = func(ctx context.Context, db *gorm.DB, product *entity.Product, id int64) error {
		product.ID = id
		product.Images = make([]entity.ProductImage, 5)
		for i := range product.Images {
			product.Images[i] = entity.ProductImage{ProductID: id, ImageURL: "http://cdn/x.jpg", Position: i}
		}
		return nil
	}

	_, err := f.Usecase.UploadImage(context.Background(), dto.UploadProductImageRequest{
		Actor:     dto.Actor{UserID: 1, IsAdmin: true},
		ProductID: 9, Filename: "photo.jpg", ContentType: "image/jpeg", Size: 4, Body: bodyReader("data"),
	})

	require.Error(t, err)
	require.Equal(t, http.StatusBadRequest, errkit.GetHTTPError(err).HTTPCode)
}

func TestProductUsecaseImpl_GetByID_AttachesSeller(t *testing.T) {
	f := newProductUsecase(t)
	sellerID := int64(9)
	f.Product.FindByIDFunc = func(ctx context.Context, db *gorm.DB, p *entity.Product, id int64) error {
		*p = entity.Product{ID: id, Name: "Phone X", Status: entity.ProductStatusActive, SellerID: &sellerID}
		return nil
	}
	f.Product.AttachSellersFunc = func(ctx context.Context, db *gorm.DB, productList *entity.ProductList) error {
		for i := range *productList {
			(*productList)[i].Seller = &entity.User{ID: 9, Username: "alice", Name: "Alice Store", AvatarURL: "https://cdn.example/a.png"}
		}
		return nil
	}

	res, err := f.Usecase.GetByID(context.Background(), dto.GetProductRequest{ID: 5})

	require.NoError(t, err)
	require.NotNil(t, res.Seller)
	require.Equal(t, int64(9), res.Seller.ID)
	require.Equal(t, "alice", res.Seller.Username)
	require.Equal(t, "Alice Store", res.Seller.Name)
	require.Equal(t, "https://cdn.example/a.png", res.Seller.AvatarURL)
}

func TestProductUsecaseImpl_List_AttachesSeller(t *testing.T) {
	f := newProductUsecase(t)
	f.Product.FindPageFunc = func(ctx context.Context, db *gorm.DB, productList *entity.ProductList, categoryID *int64, filterSellerID *int64, status string, onSale bool, cursor pagination.Cursor, hasCursor bool, limit int) error {
		sid := int64(9)
		*productList = entity.ProductList{{ID: 12, Name: "B", Status: entity.ProductStatusActive, SellerID: &sid}}
		return nil
	}
	f.Product.AttachSellersFunc = func(ctx context.Context, db *gorm.DB, productList *entity.ProductList) error {
		for i := range *productList {
			(*productList)[i].Seller = &entity.User{ID: 9, Username: "alice", Name: "Alice Store", AvatarURL: "https://cdn.example/a.png"}
		}
		return nil
	}

	res, err := f.Usecase.List(context.Background(), dto.ListProductsRequest{Limit: 20, IsOwner: false})

	require.NoError(t, err)
	require.Len(t, res.Items, 1)
	require.NotNil(t, res.Items[0].Seller)
	require.Equal(t, "Alice Store", res.Items[0].Seller.Name)
}

func TestProductUsecaseImpl_DeleteImage_ByID_Success(t *testing.T) {
	f := newProductUsecase(t)
	f.Product.IsImageKeyUsedFunc = func(context.Context, *gorm.DB, *bool, string) error { return nil }
	stubBeginCommit(f)
	sellerID := int64(77)
	deletedKey := ""
	f.Product.FindByIDForUpdateFunc = func(ctx context.Context, db *gorm.DB, product *entity.Product, id int64) error {
		product.ID = id
		product.SellerID = &sellerID
		product.Images = []entity.ProductImage{
			{ID: 11, ProductID: id, ImageURL: "http://127.0.0.1:9100/image/products/9/old.jpg", Position: 0},
			{ID: 12, ProductID: id, ImageURL: "http://127.0.0.1:9100/image/products/9/new.jpg", Position: 1},
		}
		return nil
	}
	f.Product.DeleteImageByIDFunc = func(ctx context.Context, db *gorm.DB, imageID int64, productID int64) error {
		require.Equal(t, int64(11), imageID)
		require.Equal(t, int64(9), productID)
		return nil
	}
	f.S3.DeleteObjectFunc = func(ctx context.Context, req dto.S3DeleteObjectRequest) (dto.S3DeleteObjectResponse, error) {
		deletedKey = req.Key
		return dto.S3DeleteObjectResponse{Deleted: true}, nil
	}
	f.Product.FindByIDFunc = func(ctx context.Context, db *gorm.DB, product *entity.Product, id int64) error {
		product.ID = id
		product.SellerID = &sellerID
		product.Images = []entity.ProductImage{
			{ID: 12, ProductID: id, ImageURL: "http://127.0.0.1:9100/image/products/9/new.jpg", Position: 1},
		}
		return nil
	}

	res, err := f.Usecase.DeleteImage(context.Background(), dto.DeleteProductImageRequest{
		ProductID: 9, Actor: dto.Actor{UserID: 77}, ImageID: 11, Selector: dto.DeleteProductImageByID,
	})

	require.NoError(t, err)
	require.Len(t, res.Images, 1)
	require.Equal(t, "http://127.0.0.1:9100/image/products/9/new.jpg", res.Images[0])
	require.Contains(t, deletedKey, "products/9/old.jpg")
}

func TestProductUsecaseImpl_DeleteImage_ByURL_Success(t *testing.T) {
	f := newProductUsecase(t)
	f.Product.IsImageKeyUsedFunc = func(context.Context, *gorm.DB, *bool, string) error { return nil }
	stubBeginCommit(f)
	sellerID := int64(77)
	target := "http://cdn.example/wrong.jpg"
	f.Product.FindByIDForUpdateFunc = func(ctx context.Context, db *gorm.DB, product *entity.Product, id int64) error {
		product.ID = id
		product.SellerID = &sellerID
		product.Images = []entity.ProductImage{
			{ID: 11, ProductID: id, ImageURL: target, Position: 0},
		}
		return nil
	}
	f.Product.DeleteImageByURLFunc = func(ctx context.Context, db *gorm.DB, imageURL string, productID int64) error {
		require.Equal(t, target, imageURL)
		require.Equal(t, int64(9), productID)
		return nil
	}
	f.S3.DeleteObjectFunc = func(ctx context.Context, req dto.S3DeleteObjectRequest) (dto.S3DeleteObjectResponse, error) {
		return dto.S3DeleteObjectResponse{Deleted: true}, nil
	}
	f.Product.FindByIDFunc = func(ctx context.Context, db *gorm.DB, product *entity.Product, id int64) error {
		product.ID = id
		product.SellerID = &sellerID
		return nil
	}

	res, err := f.Usecase.DeleteImage(context.Background(), dto.DeleteProductImageRequest{
		ProductID: 9, Actor: dto.Actor{UserID: 77}, ImageURL: target, Selector: dto.DeleteProductImageByURL,
	})

	require.NoError(t, err)
	require.Empty(t, res.Images)
}

func TestProductUsecaseImpl_DeleteImage_KeepsFilesThatAreNotFree(t *testing.T) {
	for name, tc := range map[string]struct {
		url  string
		used bool
	}{
		"file of another user":         {"http://127.0.0.1:9100/image/avatars/3/face.jpg", false},
		"file of another product":      {"http://127.0.0.1:9100/image/products/90/a.jpg", false},
		"still in an order or gallery": {"http://127.0.0.1:9100/image/products/9/a.jpg", true},
	} {
		t.Run(name, func(t *testing.T) {
			f := newProductUsecase(t)
			stubBeginCommit(f)
			sellerID := int64(77)
			f.Product.FindByIDForUpdateFunc = func(_ context.Context, _ *gorm.DB, product *entity.Product, id int64) error {
				*product = entity.Product{ID: id, SellerID: &sellerID, Images: []entity.ProductImage{{ID: 11, ProductID: id, ImageURL: tc.url}}}
				return nil
			}
			f.Product.FindByIDFunc = f.Product.FindByIDForUpdateFunc
			f.Product.DeleteImageByIDFunc = func(context.Context, *gorm.DB, int64, int64) error { return nil }
			f.Product.IsImageKeyUsedFunc = func(_ context.Context, _ *gorm.DB, used *bool, key string) error {
				require.Equal(t, "products/9/a.jpg", key)
				*used = tc.used
				return nil
			}

			_, err := f.Usecase.DeleteImage(context.Background(), dto.DeleteProductImageRequest{
				ProductID: 9, Actor: dto.Actor{UserID: 77}, ImageID: 11, Selector: dto.DeleteProductImageByID,
			})
			require.NoError(t, err)
			require.Empty(t, f.S3.DeleteObjectCalls())
		})
	}
}

func TestProductUsecaseImpl_DeleteImage_Fail_NotSeller(t *testing.T) {
	f := newProductUsecase(t)
	stubBeginCommit(f)
	sellerID := int64(88)
	f.Product.FindByIDForUpdateFunc = func(ctx context.Context, db *gorm.DB, product *entity.Product, id int64) error {
		product.ID = id
		product.SellerID = &sellerID
		return nil
	}
	f.Product.DeleteImageByIDFunc = func(ctx context.Context, db *gorm.DB, imageID int64, productID int64) error {
		t.Fatal("must not delete another seller image")
		return nil
	}

	_, err := f.Usecase.DeleteImage(context.Background(), dto.DeleteProductImageRequest{
		ProductID: 9, Actor: dto.Actor{UserID: 77}, ImageID: 11, Selector: dto.DeleteProductImageByID,
	})

	require.Error(t, err)
	require.Equal(t, http.StatusForbidden, errkit.GetHTTPError(err).HTTPCode)
}

func TestProductUsecaseImpl_DeleteImage_Fail_MissingSelectorValue(t *testing.T) {
	f := newProductUsecase(t)

	_, err := f.Usecase.DeleteImage(context.Background(), dto.DeleteProductImageRequest{
		ProductID: 9, Actor: dto.Actor{UserID: 77}, Selector: dto.DeleteProductImageByID,
	})

	require.Error(t, err)
	require.Equal(t, http.StatusBadRequest, errkit.GetHTTPError(err).HTTPCode)
}
