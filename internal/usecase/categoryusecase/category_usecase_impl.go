package categoryusecase

import (
	"context"
	"errors"
	"net/http"

	"github.com/Hidayathamir/storee/internal/converter"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/validatorkit"
)

func (u *CategoryUsecaseImpl) Create(ctx context.Context, req dto.CreateCategoryRequest) (dto.CategoryResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.CategoryResponse{}, errkit.AddFuncName(err, "categoryusecase.(*CategoryUsecaseImpl).Create")
	}

	category := entity.Category{}
	converter.DtoCreateCategoryRequestToEntityCategory(req, &category)

	if category.ParentID != nil {
		err := u.ensureParentExists(ctx, *category.ParentID, "categoryusecase.(*CategoryUsecaseImpl).Create")
		if err != nil {
			return dto.CategoryResponse{}, err
		}
	}

	err = u.CategoryRepository.Create(ctx, u.DB, &category)
	if err != nil {
		return dto.CategoryResponse{}, errkit.AddFuncName(err, "categoryusecase.(*CategoryUsecaseImpl).Create")
	}

	res := dto.CategoryResponse{}
	converter.EntityCategoryToDtoCategoryResponse(category, &res)

	return res, nil
}

func (u *CategoryUsecaseImpl) Update(ctx context.Context, req dto.UpdateCategoryRequest) (dto.CategoryResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.CategoryResponse{}, errkit.AddFuncName(err, "categoryusecase.(*CategoryUsecaseImpl).Update")
	}

	category := entity.Category{}
	err = u.CategoryRepository.FindByID(ctx, u.DB, &category, req.ID)
	if err != nil {
		return dto.CategoryResponse{}, errkit.AddFuncName(err, "categoryusecase.(*CategoryUsecaseImpl).Update")
	}

	converter.DtoUpdateCategoryRequestToEntityCategory(req, &category)

	if category.ParentID != nil {
		if *category.ParentID == category.ID {
			err = errkit.SetMessage(errkit.SetCode(errors.New("category cannot be its own parent"), http.StatusBadRequest), "category cannot be its own parent")
			return dto.CategoryResponse{}, errkit.AddFuncName(err, "categoryusecase.(*CategoryUsecaseImpl).Update")
		}

		err := u.ensureParentExists(ctx, *category.ParentID, "categoryusecase.(*CategoryUsecaseImpl).Update")
		if err != nil {
			return dto.CategoryResponse{}, err
		}

		err = u.ensureNotDescendantOf(ctx, *category.ParentID, category.ID, "categoryusecase.(*CategoryUsecaseImpl).Update")
		if err != nil {
			return dto.CategoryResponse{}, err
		}
	}

	err = u.CategoryRepository.Update(ctx, u.DB, &category)
	if err != nil {
		return dto.CategoryResponse{}, errkit.AddFuncName(err, "categoryusecase.(*CategoryUsecaseImpl).Update")
	}

	res := dto.CategoryResponse{}
	converter.EntityCategoryToDtoCategoryResponse(category, &res)

	return res, nil
}

func (u *CategoryUsecaseImpl) Delete(ctx context.Context, req dto.DeleteCategoryRequest) error {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return errkit.AddFuncName(err, "categoryusecase.(*CategoryUsecaseImpl).Delete")
	}

	category := entity.Category{}
	err = u.CategoryRepository.FindByID(ctx, u.DB, &category, req.ID)
	if err != nil {
		return errkit.AddFuncName(err, "categoryusecase.(*CategoryUsecaseImpl).Delete")
	}

	children, err := u.CategoryRepository.CountChildren(ctx, u.DB, category.ID)
	if err != nil {
		return errkit.AddFuncName(err, "categoryusecase.(*CategoryUsecaseImpl).Delete")
	}
	if children > 0 {
		err = errkit.SetMessage(errkit.SetCode(errors.New("category has children"), http.StatusConflict), "category has children")
		return errkit.AddFuncName(err, "categoryusecase.(*CategoryUsecaseImpl).Delete")
	}

	products, err := u.CategoryRepository.CountProducts(ctx, u.DB, category.ID)
	if err != nil {
		return errkit.AddFuncName(err, "categoryusecase.(*CategoryUsecaseImpl).Delete")
	}
	if products > 0 {
		err = errkit.SetMessage(errkit.SetCode(errors.New("category has products"), http.StatusConflict), "category has products")
		return errkit.AddFuncName(err, "categoryusecase.(*CategoryUsecaseImpl).Delete")
	}

	err = u.CategoryRepository.Delete(ctx, u.DB, &category)
	if err != nil {
		return errkit.AddFuncName(err, "categoryusecase.(*CategoryUsecaseImpl).Delete")
	}

	return nil
}

func (u *CategoryUsecaseImpl) Tree(ctx context.Context) ([]dto.CategoryResponse, error) {
	categoryList := entity.CategoryList{}
	err := u.CategoryRepository.FindAll(ctx, u.DB, &categoryList)
	if err != nil {
		return nil, errkit.AddFuncName(err, "categoryusecase.(*CategoryUsecaseImpl).Tree")
	}

	output := buildCategoryTree(categoryList)

	return output, nil
}

func (u *CategoryUsecaseImpl) ensureNotDescendantOf(ctx context.Context, newParentID int64, categoryID int64, caller string) error {
	visited := map[int64]bool{}
	currentID := newParentID

	for {
		if currentID == categoryID {
			err := errkit.SetMessage(errkit.SetCode(errors.New("category cannot be moved under its own descendant"), http.StatusBadRequest), "category cannot be moved under its own descendant")
			return errkit.AddFuncName(err, caller)
		}

		if visited[currentID] {
			return nil
		}
		visited[currentID] = true

		ancestor := entity.Category{}
		err := u.CategoryRepository.FindByID(ctx, u.DB, &ancestor, currentID)
		if err != nil {
			return errkit.AddFuncName(err, caller)
		}

		if ancestor.ParentID == nil {
			return nil
		}

		currentID = *ancestor.ParentID
	}
}

func (u *CategoryUsecaseImpl) ensureParentExists(ctx context.Context, parentID int64, caller string) error {
	parent := entity.Category{}
	err := u.CategoryRepository.FindByID(ctx, u.DB, &parent, parentID)
	if err != nil {
		return errkit.AddFuncName(err, caller)
	}

	return nil
}

func buildCategoryTree(categoryList entity.CategoryList) []dto.CategoryResponse {
	nodes := make(map[int64]*dto.CategoryResponse, len(categoryList))

	for _, category := range categoryList {
		item := dto.CategoryResponse{}
		converter.EntityCategoryToDtoCategoryResponse(category, &item)
		node := item
		nodes[category.ID] = &node
	}

	// The reason the tree is materialized by recursion from the parent map is
	// because appending value copies to parents would freeze each child before
	// its own children were attached.
	childrenOf := make(map[int64][]int64, len(categoryList))
	rootIDs := make([]int64, 0, len(categoryList))

	for _, category := range categoryList {
		if category.ParentID == nil {
			rootIDs = append(rootIDs, category.ID)
			continue
		}

		if _, ok := nodes[*category.ParentID]; !ok {
			rootIDs = append(rootIDs, category.ID)
			continue
		}

		childrenOf[*category.ParentID] = append(childrenOf[*category.ParentID], category.ID)
	}

	// The reason materialize carries a visited set is because a parent cycle
	// would otherwise recurse forever instead of dropping the repeated node.
	var materialize func(id int64, visited map[int64]bool) dto.CategoryResponse

	materialize = func(id int64, visited map[int64]bool) dto.CategoryResponse {
		res := *nodes[id]
		visited[id] = true
		for _, childID := range childrenOf[id] {
			if visited[childID] {
				continue
			}
			res.Children = append(res.Children, materialize(childID, visited))
		}
		return res
	}

	roots := make([]dto.CategoryResponse, 0, len(rootIDs))
	for _, id := range rootIDs {
		roots = append(roots, materialize(id, map[int64]bool{}))
	}

	return roots
}
