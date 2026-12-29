package entity_test

import (
	"math"
	"testing"

	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/stretchr/testify/require"
)

func TestShippingOptions(t *testing.T) {
	for name, tc := range map[string]struct {
		province string
		grams    int64
		want     int64
	}{
		"no weight is one kilogram":    {"DKI Jakarta", 0, 12000},
		"one kilogram":                 {"Jawa Barat", 1000, 12000},
		"a started kilogram":           {"banten", 1001, 24000},
		"islands of Riau":              {"Kepulauan Riau", 1000, 25000},
		"Bali":                         {"Bali", 1000, 22000},
		"Kalimantan":                   {"Kalimantan Timur", 1000, 35000},
		"Sulawesi":                     {"Gorontalo", 1000, 38000},
		"a city that starts like Bali": {"Balikpapan, Kalimantan Timur", 1000, 35000},
		"a short name":                 {"Jabar", 1000, 12000},
		"English":                      {"West Nusa Tenggara", 1000, 22000},
		"with dots":                    {"D.I. Yogyakarta", 1000, 12000},
		"Papua":                        {"Papua", 1000, 85000},
		"unknown is the farthest":      {"Atlantis", 1000, 85000},
		"the heaviest parcel is fine":  {"Papua", entity.MaxParcelGrams, 85000 * 1_000_000},
	} {
		t.Run(name, func(t *testing.T) {
			options := entity.ShippingOptions(tc.province, tc.grams)
			require.Equal(t, entity.ShippingOption{Code: "jne_reg", Courier: "JNE", Service: "REG", Cost: tc.want}, options[0])
			for _, option := range options {
				require.Positive(t, option.Cost)
			}
		})
	}
}

func TestPickShipping(t *testing.T) {
	options := entity.ShippingOptions("Bali", 1000)
	option, ok := entity.PickShipping(options, "")
	require.True(t, ok)
	require.Equal(t, "jne_reg", option.Code)
	option, ok = entity.PickShipping(options, "sicepat_halu")
	require.True(t, ok)
	require.Equal(t, int64(18000), option.Cost)
	_, ok = entity.PickShipping(options, "pigeon")
	require.False(t, ok)
}

func TestAddWeight(t *testing.T) {
	parcel, ok := entity.AddWeight(500, 200, 3)
	require.True(t, ok)
	require.Equal(t, int64(1100), parcel)
	_, ok = entity.AddWeight(0, 100000, math.MaxInt64)
	require.False(t, ok)
	_, ok = entity.AddWeight(entity.MaxParcelGrams, 1, 1)
	require.False(t, ok)
}
