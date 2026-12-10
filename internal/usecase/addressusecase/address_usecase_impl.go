package addressusecase

import (
	"context"
	"net/http"

	"github.com/Hidayathamir/storee/internal/converter"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/validatorkit"
	"gorm.io/gorm"
)

func (u *AddressUsecaseImpl) Create(ctx context.Context, req dto.CreateAddressRequest) (dto.AddressResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.AddressResponse{}, errkit.AddFuncName(err, "addressusecase.(*AddressUsecaseImpl).Create")
	}

	address := entity.Address{}
	converter.DtoCreateAddressRequestToEntityAddress(req, &address)

	err = u.DB.Transaction(func(tx *gorm.DB) error {
		if address.IsDefault {
			err := u.AddressRepository.ClearDefault(ctx, tx, address.UserID)
			if err != nil {
				return errkit.AddFuncName(err, "addressusecase.(*AddressUsecaseImpl).Create")
			}
		}

		err := u.AddressRepository.Create(ctx, tx, &address)
		if err != nil {
			return errkit.AddFuncName(err, "addressusecase.(*AddressUsecaseImpl).Create")
		}
		return nil
	})
	if err != nil {
		return dto.AddressResponse{}, errkit.AddFuncName(err, "addressusecase.(*AddressUsecaseImpl).Create")
	}

	res := dto.AddressResponse{}
	converter.EntityAddressToDtoAddressResponse(address, &res)

	return res, nil
}

func (u *AddressUsecaseImpl) Update(ctx context.Context, req dto.UpdateAddressRequest) (dto.AddressResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.AddressResponse{}, errkit.AddFuncName(err, "addressusecase.(*AddressUsecaseImpl).Update")
	}

	address := entity.Address{}
	err = u.AddressRepository.FindByID(ctx, u.DB, &address, req.ID, req.UserID)
	if err != nil {
		return dto.AddressResponse{}, errkit.AddFuncName(err, "addressusecase.(*AddressUsecaseImpl).Update")
	}

	converter.DtoUpdateAddressRequestToEntityAddress(req, &address)

	err = u.DB.Transaction(func(tx *gorm.DB) error {
		if address.IsDefault {
			err := u.AddressRepository.ClearDefault(ctx, tx, req.UserID)
			if err != nil {
				return errkit.AddFuncName(err, "addressusecase.(*AddressUsecaseImpl).Update")
			}
		}

		err := u.AddressRepository.Update(ctx, tx, &address)
		if err != nil {
			return errkit.AddFuncName(err, "addressusecase.(*AddressUsecaseImpl).Update")
		}
		return nil
	})
	if err != nil {
		return dto.AddressResponse{}, errkit.AddFuncName(err, "addressusecase.(*AddressUsecaseImpl).Update")
	}

	res := dto.AddressResponse{}
	converter.EntityAddressToDtoAddressResponse(address, &res)

	return res, nil
}

func (u *AddressUsecaseImpl) Delete(ctx context.Context, req dto.DeleteAddressRequest) error {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return errkit.AddFuncName(err, "addressusecase.(*AddressUsecaseImpl).Delete")
	}

	address := entity.Address{}
	err = u.AddressRepository.FindByID(ctx, u.DB, &address, req.ID, req.UserID)
	if err != nil {
		return errkit.AddFuncName(err, "addressusecase.(*AddressUsecaseImpl).Delete")
	}

	err = u.AddressRepository.Delete(ctx, u.DB, &address)
	if err != nil {
		return errkit.AddFuncName(err, "addressusecase.(*AddressUsecaseImpl).Delete")
	}

	return nil
}

func (u *AddressUsecaseImpl) GetByID(ctx context.Context, req dto.GetAddressRequest) (dto.AddressResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.AddressResponse{}, errkit.AddFuncName(err, "addressusecase.(*AddressUsecaseImpl).GetByID")
	}

	address := entity.Address{}
	err = u.AddressRepository.FindByID(ctx, u.DB, &address, req.ID, req.UserID)
	if err != nil {
		return dto.AddressResponse{}, errkit.AddFuncName(err, "addressusecase.(*AddressUsecaseImpl).GetByID")
	}

	res := dto.AddressResponse{}
	converter.EntityAddressToDtoAddressResponse(address, &res)

	return res, nil
}

func (u *AddressUsecaseImpl) List(ctx context.Context, req dto.ListAddressesRequest) ([]dto.AddressResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return nil, errkit.AddFuncName(err, "addressusecase.(*AddressUsecaseImpl).List")
	}

	addressList := entity.AddressList{}
	err = u.AddressRepository.FindByUserID(ctx, u.DB, &addressList, req.UserID)
	if err != nil {
		return nil, errkit.AddFuncName(err, "addressusecase.(*AddressUsecaseImpl).List")
	}

	res := make([]dto.AddressResponse, 0, len(addressList))
	for _, address := range addressList {
		item := dto.AddressResponse{}
		converter.EntityAddressToDtoAddressResponse(address, &item)
		res = append(res, item)
	}

	return res, nil
}

func (u *AddressUsecaseImpl) SetDefault(ctx context.Context, req dto.SetDefaultAddressRequest) (dto.AddressResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.AddressResponse{}, errkit.AddFuncName(err, "addressusecase.(*AddressUsecaseImpl).SetDefault")
	}

	address := entity.Address{}
	err = u.AddressRepository.FindByID(ctx, u.DB, &address, req.ID, req.UserID)
	if err != nil {
		return dto.AddressResponse{}, errkit.AddFuncName(err, "addressusecase.(*AddressUsecaseImpl).SetDefault")
	}

	err = u.DB.Transaction(func(tx *gorm.DB) error {
		err := u.AddressRepository.ClearDefault(ctx, tx, req.UserID)
		if err != nil {
			return errkit.AddFuncName(err, "addressusecase.(*AddressUsecaseImpl).SetDefault")
		}

		err = u.markDefault(ctx, tx, &address)
		if err != nil {
			return errkit.AddFuncName(err, "addressusecase.(*AddressUsecaseImpl).SetDefault")
		}
		return nil
	})
	if err != nil {
		return dto.AddressResponse{}, errkit.AddFuncName(err, "addressusecase.(*AddressUsecaseImpl).SetDefault")
	}

	res := dto.AddressResponse{}
	converter.EntityAddressToDtoAddressResponse(address, &res)

	return res, nil
}

func (u *AddressUsecaseImpl) markDefault(ctx context.Context, db *gorm.DB, address *entity.Address) error {
	address.IsDefault = true

	err := u.AddressRepository.Update(ctx, db, address)
	if err != nil {
		return errkit.AddFuncName(err, "addressusecase.(*AddressUsecaseImpl).markDefault")
	}

	return nil
}
