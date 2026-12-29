package converter

import (
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
)

func EntityShippingOptionsToDtoShippingOptions(options []entity.ShippingOption) []dto.ShippingOption {
	res := make([]dto.ShippingOption, 0, len(options))
	for _, option := range options {
		res = append(res, dto.ShippingOption(option))
	}
	return res
}

// DtoShippingChoicesToCodes returns the chosen code of each seller.
func DtoShippingChoicesToCodes(choices []dto.ShippingChoice) map[int64]string {
	codes := make(map[int64]string, len(choices))
	for _, choice := range choices {
		codes[choice.SellerID] = choice.Code
	}
	return codes
}
