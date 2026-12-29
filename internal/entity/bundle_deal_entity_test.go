package entity_test

import (
	"math"
	"testing"

	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/stretchr/testify/require"
)

func TestBundleDealList_Discounts(t *testing.T) {
	deals := entity.BundleDealList{
		{SellerID: 1, MinQuantity: 3, Percent: 10, Products: []entity.BundleDealProduct{{ProductID: 10}, {ProductID: 11}}},
		{SellerID: 1, MinQuantity: 2, Percent: 50, Products: []entity.BundleDealProduct{{ProductID: 12}}},
		{SellerID: 2, MinQuantity: 2, Percent: 99, Products: []entity.BundleDealProduct{{ProductID: 20}}},
	}
	for _, test := range []struct {
		name  string
		lines []entity.BundleLine
		want  map[int64]int64
	}{
		{"nothing in the cart", nil, map[int64]int64{}},
		{"one unit too few", []entity.BundleLine{{10, 2, 2000}, {12, 1, 500}}, map[int64]int64{}},
		{"two products together", []entity.BundleLine{{10, 2, 2000}, {11, 1, 999}, {99, 9, 9000}}, map[int64]int64{1: 299}},
		{"two deals of one shop", []entity.BundleLine{{10, 3, 3000}, {12, 2, 1000}}, map[int64]int64{1: 800}},
		{"a very large amount", []entity.BundleLine{{20, 2, math.MaxInt64}}, map[int64]int64{2: math.MaxInt64/100*99 + math.MaxInt64%100*99/100}},
	} {
		t.Run(test.name, func(t *testing.T) {
			require.Equal(t, test.want, deals.Discounts(test.lines))
		})
	}
}
