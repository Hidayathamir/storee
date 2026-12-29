package entity_test

import (
	"testing"
	"time"

	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/stretchr/testify/require"
)

func TestVoucher_CheckUse(t *testing.T) {
	now := time.Now()
	shop := int64(7)
	valid := entity.Voucher{DiscountType: entity.VoucherDiscountAmount, ExpiresAt: now.Add(time.Hour), UsageLimit: 5, UsedCount: 4, PerUserLimit: 2, MinSpend: 100}
	bySeller := map[int64]int64{7: 100, 8: 300}

	for _, test := range []struct {
		change   func(*entity.Voucher)
		used     int64
		shipping bool
		want     string
		eligible int64
	}{
		{change: func(*entity.Voucher) {}, used: 1, eligible: 400},
		{change: func(v *entity.Voucher) { v.SellerID = &shop }, eligible: 100},
		{change: func(v *entity.Voucher) { v.DiscountType = entity.VoucherDiscountShipping }, shipping: true, eligible: 400},
		{change: func(v *entity.Voucher) { v.DiscountType = entity.VoucherDiscountShipping }, want: "this is a free shipping voucher"},
		{change: func(*entity.Voucher) {}, shipping: true, want: "this is not a free shipping voucher"},
		{change: func(v *entity.Voucher) { v.ExpiresAt = now }, want: "voucher expired"},
		{change: func(v *entity.Voucher) { v.UsedCount = 5 }, want: "voucher exhausted"},
		{change: func(*entity.Voucher) {}, used: 2, want: "voucher already used"},
		{change: func(v *entity.Voucher) { v.SellerID = new(int64(9)) }, want: "voucher is for another shop"},
		{change: func(v *entity.Voucher) { v.SellerID = &shop; v.MinSpend = 101 }, want: "voucher minimum spend not met"},
	} {
		voucher := valid
		test.change(&voucher)
		eligible, err := voucher.CheckUse(now, test.used, test.shipping, 400, bySeller)
		if test.want != "" {
			require.ErrorContains(t, err, test.want)
			continue
		}
		require.NoError(t, err)
		require.Equal(t, test.eligible, eligible)
	}
}
