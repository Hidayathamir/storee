package converter

import (
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
)

const defaultAddressLabel = "home"

func DtoCreateAddressRequestToEntityAddress(req dto.CreateAddressRequest, address *entity.Address) {
	address.UserID = req.UserID
	address.RecipientName = req.RecipientName
	address.Phone = req.Phone
	address.Label = addressLabel(req.Label)
	address.Province = req.Province
	address.City = req.City
	address.District = req.District
	address.PostalCode = req.PostalCode
	address.Detail = req.Detail
	address.IsDefault = req.IsDefault
}

func DtoUpdateAddressRequestToEntityAddress(req dto.UpdateAddressRequest, address *entity.Address) {
	address.RecipientName = req.RecipientName
	address.Phone = req.Phone
	address.Label = addressLabel(req.Label)
	address.Province = req.Province
	address.City = req.City
	address.District = req.District
	address.PostalCode = req.PostalCode
	address.Detail = req.Detail
	if req.IsDefault != nil {
		address.IsDefault = *req.IsDefault
	}
}

func EntityAddressToDtoAddressResponse(address entity.Address, res *dto.AddressResponse) {
	res.ID = address.ID
	res.UserID = address.UserID
	res.RecipientName = address.RecipientName
	res.Phone = address.Phone
	res.Label = address.Label
	res.Province = address.Province
	res.City = address.City
	res.District = address.District
	res.PostalCode = address.PostalCode
	res.Detail = address.Detail
	res.IsDefault = address.IsDefault
	res.CreatedAt = address.CreatedAt
	res.UpdatedAt = address.UpdatedAt
}

func addressLabel(label string) string {
	if label == "" {
		return defaultAddressLabel
	}
	return label
}
