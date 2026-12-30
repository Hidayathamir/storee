package e2etest

import (
	"fmt"
	"net/http"
	"sync"
	"testing"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/stretchr/testify/require"
)

func payoutRequest(id int, amount int64) dto.CreatePayoutRequest {
	return dto.CreatePayoutRequest{RequestID: fmt.Sprintf("5b7a1a52-6c0f-4a5e-9f0f-%012d", id), Amount: amount, BankName: "BCA", AccountNumber: "0012345678", AccountName: "Shop Owner"}
}

// TestSellerPayout moves the money of one completed order, and never more than that.
func TestSellerPayout(t *testing.T) {
	s := seedTwoShops(t)
	require.NoError(t, db.Exec("update product_variants set price = 20000 where id = ?", s.lamp).Error)
	lamp, _ := s.ship(t, "")
	require.Equal(t, dto.SellerBalanceResponse{Held: 40000}, balanceOf(t, s.owner))
	requireStatus(t, http.StatusConflict, s.owner, http.MethodPost, "/api/payouts", payoutRequest(1, 10000))
	requireStatus(t, http.StatusOK, s.buyer, http.MethodPost, fmt.Sprintf("/api/orders/%d/complete", lamp.ID), nil)

	requireStatus(t, http.StatusUnauthorized, "", http.MethodPost, "/api/payouts", payoutRequest(1, 10000))
	requireStatus(t, http.StatusConflict, s.rival, http.MethodPost, "/api/payouts", payoutRequest(1, 10000))
	requireStatus(t, http.StatusBadRequest, s.owner, http.MethodPost, "/api/payouts", payoutRequest(1, 9999))
	first := createdID(t, s.owner, "/api/payouts", payoutRequest(1, 10000))
	require.Equal(t, first, createdID(t, s.owner, "/api/payouts", payoutRequest(1, 10000)), "a request that is sent twice makes one payout")
	require.Equal(t, dto.SellerBalanceResponse{Released: 40000, PaidOut: 10000, Available: 30000}, balanceOf(t, s.owner))

	// A later payout can use the same bank account, but only the own one.
	again := payoutRequest(2, 15000)
	again.BankName, again.AccountNumber, again.AccountName = "", "", ""
	requireStatus(t, http.StatusBadRequest, s.owner, http.MethodPost, "/api/payouts", again)
	again.FromPayoutID = first
	requireStatus(t, http.StatusNotFound, s.rival, http.MethodPost, "/api/payouts", again)
	second := createdID(t, s.owner, "/api/payouts", again)
	list := getData[dto.ListPayoutsResponse](t, s.owner, "/api/payouts").Items
	require.Equal(t, second, list[0].ID)
	require.Equal(t, []string{"BCA", "5678", "Shop Owner"}, []string{list[0].BankName, list[0].AccountEnding, list[0].AccountName})

	// Ten requests at the same time share the last 15,000.
	statuses := make([]int, 10)
	wait := sync.WaitGroup{}
	for i := range statuses {
		wait.Go(func() {
			statuses[i], _ = doProductRequest(t, s.owner, http.MethodPost, "/api/payouts", payoutRequest(100+i, 15000))
		})
	}
	wait.Wait()
	count := map[int]int{}
	for _, status := range statuses {
		count[status]++
	}
	require.Equal(t, map[int]int{http.StatusOK: 1, http.StatusConflict: 9}, count)
	require.Equal(t, dto.SellerBalanceResponse{Released: 40000, PaidOut: 40000}, balanceOf(t, s.owner))

	page := getData[dto.ListPayoutsResponse](t, s.owner, "/api/payouts?limit=2")
	require.Len(t, page.Items, 2)
	require.True(t, page.HasMore)
	page = getData[dto.ListPayoutsResponse](t, s.owner, "/api/payouts?limit=2&cursor="+page.NextCursor)
	require.Len(t, page.Items, 1)
	require.Equal(t, first, page.Items[0].ID)
	require.Equal(t, "5678", page.Items[0].AccountEnding)
	require.Empty(t, getData[dto.ListPayoutsResponse](t, s.rival, "/api/payouts").Items)
}
