package categoryusecase_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func validCreateCategoryRequest() dto.CreateCategoryRequest {
	return dto.CreateCategoryRequest{
		Name: "Electronics",
		Slug: "electronics",
	}
}

func TestCategoryUsecaseImpl_Create_Success(t *testing.T) {
	u, repo, _ := newCategoryUsecase(t)

	req := validCreateCategoryRequest()

	repo.CreateFunc = func(ctx context.Context, db *gorm.DB, category *entity.Category) error {
		category.ID = 7
		require.Equal(t, "Electronics", category.Name)
		require.Equal(t, "electronics", category.Slug)
		require.Nil(t, category.ParentID)
		return nil
	}

	res, err := u.Create(context.Background(), req)

	require.NoError(t, err)
	require.Equal(t, int64(7), res.ID)
	require.Equal(t, "Electronics", res.Name)
	require.Nil(t, res.ParentID)
}

func TestCategoryUsecaseImpl_Create_WithParent_Success(t *testing.T) {
	u, repo, _ := newCategoryUsecase(t)

	req := validCreateCategoryRequest()
	req.Name = "Phones"
	req.Slug = "phones"
	req.ParentID = categoryPtr(1)

	repo.FindByIDFunc = func(ctx context.Context, db *gorm.DB, category *entity.Category, id int64) error {
		require.Equal(t, int64(1), id)
		category.ID = id
		category.Name = "Electronics"
		return nil
	}

	repo.CreateFunc = func(ctx context.Context, db *gorm.DB, category *entity.Category) error {
		category.ID = 8
		require.NotNil(t, category.ParentID)
		require.Equal(t, int64(1), *category.ParentID)
		return nil
	}

	res, err := u.Create(context.Background(), req)

	require.NoError(t, err)
	require.Equal(t, int64(8), res.ID)
	require.NotNil(t, res.ParentID)
	require.Equal(t, int64(1), *res.ParentID)
}

func TestCategoryUsecaseImpl_Create_Fail_ParentNotFound(t *testing.T) {
	u, repo, _ := newCategoryUsecase(t)

	req := validCreateCategoryRequest()
	req.ParentID = categoryPtr(99)

	repo.FindByIDFunc = func(ctx context.Context, db *gorm.DB, category *entity.Category, id int64) error {
		return assert.AnError
	}

	createCalled := false
	repo.CreateFunc = func(ctx context.Context, db *gorm.DB, category *entity.Category) error {
		createCalled = true
		return nil
	}

	res, err := u.Create(context.Background(), req)

	require.Error(t, err)
	require.Equal(t, dto.CategoryResponse{}, res)
	require.False(t, createCalled)
}

func TestCategoryUsecaseImpl_Create_Fail_ValidateStruct(t *testing.T) {
	u, repo, _ := newCategoryUsecase(t)

	req := validCreateCategoryRequest()
	req.Name = ""

	createCalled := false
	repo.CreateFunc = func(ctx context.Context, db *gorm.DB, category *entity.Category) error {
		createCalled = true
		return nil
	}

	res, err := u.Create(context.Background(), req)

	require.Error(t, err)
	require.Equal(t, dto.CategoryResponse{}, res)
	require.False(t, createCalled)
	require.Equal(t, http.StatusBadRequest, errkit.GetHTTPError(err).HTTPCode)
}

func TestCategoryUsecaseImpl_Create_Fail_Repository(t *testing.T) {
	u, repo, _ := newCategoryUsecase(t)

	req := validCreateCategoryRequest()

	repo.CreateFunc = func(ctx context.Context, db *gorm.DB, category *entity.Category) error {
		return assert.AnError
	}

	res, err := u.Create(context.Background(), req)

	require.Error(t, err)
	require.Equal(t, dto.CategoryResponse{}, res)
}

func TestCategoryUsecaseImpl_Update_Success(t *testing.T) {
	u, repo, _ := newCategoryUsecase(t)

	req := dto.UpdateCategoryRequest{
		ID:   3,
		Name: "Gadgets",
		Slug: "gadgets",
	}

	repo.FindByIDFunc = func(ctx context.Context, db *gorm.DB, category *entity.Category, id int64) error {
		require.Equal(t, int64(3), id)
		category.ID = id
		category.Name = "Electronics"
		return nil
	}

	repo.UpdateFunc = func(ctx context.Context, db *gorm.DB, category *entity.Category) error {
		require.Equal(t, "Gadgets", category.Name)
		require.Equal(t, "gadgets", category.Slug)
		return nil
	}

	res, err := u.Update(context.Background(), req)

	require.NoError(t, err)
	require.Equal(t, int64(3), res.ID)
	require.Equal(t, "Gadgets", res.Name)
}

func TestCategoryUsecaseImpl_Update_Fail_SelfParent(t *testing.T) {
	u, repo, _ := newCategoryUsecase(t)

	req := dto.UpdateCategoryRequest{
		ID:       3,
		Name:     "Gadgets",
		Slug:     "gadgets",
		ParentID: categoryPtr(3),
	}

	repo.FindByIDFunc = func(ctx context.Context, db *gorm.DB, category *entity.Category, id int64) error {
		category.ID = id
		return nil
	}

	updateCalled := false
	repo.UpdateFunc = func(ctx context.Context, db *gorm.DB, category *entity.Category) error {
		updateCalled = true
		return nil
	}

	res, err := u.Update(context.Background(), req)

	require.Error(t, err)
	require.Equal(t, dto.CategoryResponse{}, res)
	require.False(t, updateCalled)
	require.Equal(t, http.StatusBadRequest, errkit.GetHTTPError(err).HTTPCode)
}

func TestCategoryUsecaseImpl_Update_Fail_DescendantParent(t *testing.T) {
	u, repo, _ := newCategoryUsecase(t)

	req := dto.UpdateCategoryRequest{
		ID:       1,
		Name:     "Electronics",
		Slug:     "electronics",
		ParentID: categoryPtr(3),
	}

	repo.FindByIDFunc = func(ctx context.Context, db *gorm.DB, category *entity.Category, id int64) error {
		switch id {
		case 1:
			category.ID = id
			category.Name = "Electronics"
			category.Slug = "electronics"
		case 2:
			category.ID = id
			category.Name = "Phones"
			category.ParentID = categoryPtr(1)
		case 3:
			category.ID = id
			category.Name = "Smartphones"
			category.ParentID = categoryPtr(2)
		default:
			return assert.AnError
		}
		return nil
	}

	updateCalled := false
	repo.UpdateFunc = func(ctx context.Context, db *gorm.DB, category *entity.Category) error {
		updateCalled = true
		return nil
	}

	res, err := u.Update(context.Background(), req)

	require.Error(t, err)
	require.Equal(t, dto.CategoryResponse{}, res)
	require.False(t, updateCalled)
	require.Equal(t, http.StatusBadRequest, errkit.GetHTTPError(err).HTTPCode)
}

func TestCategoryUsecaseImpl_Update_Fail_NotFound(t *testing.T) {
	u, repo, _ := newCategoryUsecase(t)

	req := dto.UpdateCategoryRequest{
		ID:   99,
		Name: "Gadgets",
		Slug: "gadgets",
	}

	repo.FindByIDFunc = func(ctx context.Context, db *gorm.DB, category *entity.Category, id int64) error {
		return assert.AnError
	}

	res, err := u.Update(context.Background(), req)

	require.Error(t, err)
	require.Equal(t, dto.CategoryResponse{}, res)
}

func TestCategoryUsecaseImpl_Delete_Success(t *testing.T) {
	u, repo, _ := newCategoryUsecase(t)

	req := dto.DeleteCategoryRequest{ID: 5}

	repo.FindByIDFunc = func(ctx context.Context, db *gorm.DB, category *entity.Category, id int64) error {
		category.ID = id
		category.Name = "Leaf"
		return nil
	}

	repo.CountChildrenFunc = func(ctx context.Context, db *gorm.DB, parentID int64) (int64, error) {
		require.Equal(t, int64(5), parentID)
		return 0, nil
	}

	repo.CountProductsFunc = func(ctx context.Context, db *gorm.DB, categoryID int64) (int64, error) {
		require.Equal(t, int64(5), categoryID)
		return 0, nil
	}

	deleted := false
	repo.DeleteFunc = func(ctx context.Context, db *gorm.DB, category *entity.Category) error {
		deleted = true
		require.Equal(t, int64(5), category.ID)
		return nil
	}

	err := u.Delete(context.Background(), req)

	require.NoError(t, err)
	require.True(t, deleted)
}

func TestCategoryUsecaseImpl_Delete_Fail_HasChildren(t *testing.T) {
	u, repo, _ := newCategoryUsecase(t)

	req := dto.DeleteCategoryRequest{ID: 1}

	repo.FindByIDFunc = func(ctx context.Context, db *gorm.DB, category *entity.Category, id int64) error {
		category.ID = id
		return nil
	}

	repo.CountChildrenFunc = func(ctx context.Context, db *gorm.DB, parentID int64) (int64, error) {
		return 2, nil
	}

	deleteCalled := false
	repo.DeleteFunc = func(ctx context.Context, db *gorm.DB, category *entity.Category) error {
		deleteCalled = true
		return nil
	}

	err := u.Delete(context.Background(), req)

	require.Error(t, err)
	require.False(t, deleteCalled)
	require.Equal(t, http.StatusConflict, errkit.GetHTTPError(err).HTTPCode)
}

func TestCategoryUsecaseImpl_Delete_Fail_HasProducts(t *testing.T) {
	u, repo, _ := newCategoryUsecase(t)

	req := dto.DeleteCategoryRequest{ID: 1}

	repo.FindByIDFunc = func(ctx context.Context, db *gorm.DB, category *entity.Category, id int64) error {
		category.ID = id
		return nil
	}

	repo.CountChildrenFunc = func(ctx context.Context, db *gorm.DB, parentID int64) (int64, error) {
		return 0, nil
	}

	repo.CountProductsFunc = func(ctx context.Context, db *gorm.DB, categoryID int64) (int64, error) {
		require.Equal(t, int64(1), categoryID)
		return 3, nil
	}

	deleteCalled := false
	repo.DeleteFunc = func(ctx context.Context, db *gorm.DB, category *entity.Category) error {
		deleteCalled = true
		return nil
	}

	err := u.Delete(context.Background(), req)

	require.Error(t, err)
	require.False(t, deleteCalled)
	require.Equal(t, http.StatusConflict, errkit.GetHTTPError(err).HTTPCode)
}

func TestCategoryUsecaseImpl_Delete_Fail_NotFound(t *testing.T) {
	u, repo, _ := newCategoryUsecase(t)

	req := dto.DeleteCategoryRequest{ID: 99}

	repo.FindByIDFunc = func(ctx context.Context, db *gorm.DB, category *entity.Category, id int64) error {
		return assert.AnError
	}

	deleteCalled := false
	repo.DeleteFunc = func(ctx context.Context, db *gorm.DB, category *entity.Category) error {
		deleteCalled = true
		return nil
	}

	err := u.Delete(context.Background(), req)

	require.Error(t, err)
	require.False(t, deleteCalled)
}

func TestCategoryUsecaseImpl_Tree_Success(t *testing.T) {
	u, repo, _ := newCategoryUsecase(t)

	repo.FindAllFunc = func(ctx context.Context, db *gorm.DB, categoryList *entity.CategoryList) error {
		parent := int64(1)
		grandparent := int64(2)
		*categoryList = entity.CategoryList{
			{ID: 1, Name: "Electronics", Slug: "electronics"},
			{ID: 2, Name: "Phones", Slug: "phones", ParentID: &parent},
			{ID: 3, Name: "Smartphones", Slug: "smartphones", ParentID: &grandparent},
			{ID: 4, Name: "Fashion", Slug: "fashion"},
			{ID: 5, Name: "Shoes", Slug: "shoes", ParentID: categoryPtr(4)},
		}
		return nil
	}

	res, err := u.Tree(context.Background())

	require.NoError(t, err)
	require.Len(t, res, 2)

	require.Equal(t, int64(1), res[0].ID)
	require.Len(t, res[0].Children, 1)
	require.Equal(t, int64(2), res[0].Children[0].ID)
	require.Len(t, res[0].Children[0].Children, 1)
	require.Equal(t, int64(3), res[0].Children[0].Children[0].ID)

	require.Equal(t, int64(4), res[1].ID)
	require.Len(t, res[1].Children, 1)
	require.Equal(t, int64(5), res[1].Children[0].ID)
}

func TestCategoryUsecaseImpl_Tree_OrphanPromotedToRoot(t *testing.T) {
	u, repo, _ := newCategoryUsecase(t)

	repo.FindAllFunc = func(ctx context.Context, db *gorm.DB, categoryList *entity.CategoryList) error {
		*categoryList = entity.CategoryList{
			{ID: 7, Name: "Orphan", Slug: "orphan", ParentID: categoryPtr(99)},
			{ID: 8, Name: "Root", Slug: "root"},
		}
		return nil
	}

	res, err := u.Tree(context.Background())

	require.NoError(t, err)
	require.Len(t, res, 2)
	require.Equal(t, int64(7), res[0].ID)
	require.NotNil(t, res[0].ParentID)
	require.Equal(t, int64(99), *res[0].ParentID)
}

func TestCategoryUsecaseImpl_Tree_Empty(t *testing.T) {
	u, repo, _ := newCategoryUsecase(t)

	repo.FindAllFunc = func(ctx context.Context, db *gorm.DB, categoryList *entity.CategoryList) error {
		return nil
	}

	res, err := u.Tree(context.Background())

	require.NoError(t, err)
	require.Empty(t, res)
	require.NotNil(t, res)
}

func TestCategoryUsecaseImpl_Tree_Fail_Repository(t *testing.T) {
	u, repo, _ := newCategoryUsecase(t)

	repo.FindAllFunc = func(ctx context.Context, db *gorm.DB, categoryList *entity.CategoryList) error {
		return assert.AnError
	}

	res, err := u.Tree(context.Background())

	require.Error(t, err)
	require.Nil(t, res)
}
