package entity

import (
	"slices"
	"strings"
	"unicode"
)

const (
	DefaultWeightGrams = 1000
	// MaxParcelGrams limits the parcel of one shop. It also keeps the cost far from an overflow.
	MaxParcelGrams = 1_000_000_000

	gramsPerKilogram = 1000
)

// ShippingOption is one courier service with its price for a parcel.
type ShippingOption struct {
	Code    string
	Courier string
	Service string
	Cost    int64
}

type shippingZone int

const (
	zoneJava shippingZone = iota
	zoneBaliNusa
	zoneSumatra
	zoneKalimantan
	zoneSulawesi
	zoneEast
)

// zoneWords has the words that buyers type for a province, because it is free text.
// Only whole words count: Balikpapan is not on Bali.
var zoneWords = map[shippingZone]string{
	zoneJava:       "jakarta dki jkt jawa java jabar jateng jatim banten yogyakarta yogya jogjakarta jogja diy",
	zoneBaliNusa:   "bali nusa ntb ntt",
	zoneSumatra:    "aceh nad sumatera sumatra sumut sumbar sumsel riau kepri jambi bengkulu lampung bangka belitung babel",
	zoneKalimantan: "kalimantan borneo kalbar kalteng kalsel kaltim kaltara",
	zoneSulawesi:   "sulawesi gorontalo sulut sulteng sulsel sultra sulbar",
}

// shippingRates holds example prices in rupiah per kilogram. No courier gives these
// prices. The first rate is the default.
var shippingRates = []struct {
	code    string
	courier string
	service string
	perKg   map[shippingZone]int64
}{
	{"jne_reg", "JNE", "REG", map[shippingZone]int64{zoneJava: 12000, zoneBaliNusa: 22000, zoneSumatra: 25000, zoneKalimantan: 35000, zoneSulawesi: 38000, zoneEast: 85000}},
	{"jnt_ez", "J&T", "EZ", map[shippingZone]int64{zoneJava: 13000, zoneBaliNusa: 23000, zoneSumatra: 26000, zoneKalimantan: 36000, zoneSulawesi: 40000, zoneEast: 90000}},
	{"sicepat_halu", "SiCepat", "HALU", map[shippingZone]int64{zoneJava: 9000, zoneBaliNusa: 18000, zoneSumatra: 20000, zoneKalimantan: 30000, zoneSulawesi: 33000, zoneEast: 75000}},
}

// ShippingOptions returns the price of every courier for a parcel. A started kilogram
// counts as a full one. An unknown province gets the price of the farthest zone.
func ShippingOptions(province string, grams int64) []ShippingOption {
	zone := zoneOf(province)
	kilograms := max(1, (grams+gramsPerKilogram-1)/gramsPerKilogram)
	options := make([]ShippingOption, 0, len(shippingRates))
	for _, rate := range shippingRates {
		options = append(options, ShippingOption{Code: rate.code, Courier: rate.courier, Service: rate.service, Cost: rate.perKg[zone] * kilograms})
	}
	return options
}

// PickShipping returns the option with this code. An empty code gives the default.
func PickShipping(options []ShippingOption, code string) (ShippingOption, bool) {
	for _, option := range options {
		if code == "" || option.Code == code {
			return option, true
		}
	}
	return ShippingOption{}, false
}

// AddWeight adds the weight of quantity items to a parcel. It returns false when the
// parcel is too heavy.
func AddWeight(parcel int64, grams int64, quantity int64) (int64, bool) {
	if grams > 0 && quantity > (MaxParcelGrams-parcel)/grams {
		return 0, false
	}
	return parcel + grams*quantity, true
}

func zoneOf(province string) shippingZone {
	words := strings.FieldsFunc(strings.ToLower(province), func(r rune) bool { return !unicode.IsLetter(r) })
	for _, word := range words {
		for zone, names := range zoneWords {
			if slices.Contains(strings.Fields(names), word) {
				return zone
			}
		}
	}
	return zoneEast
}
