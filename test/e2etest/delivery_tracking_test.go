package e2etest

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/stretchr/testify/require"
)

// TestDeliveryTracking lets the simulated courier bring a parcel to the buyer.
func TestDeliveryTracking(t *testing.T) {
	s := seedTwoShops(t)
	lamp, _ := s.ship(t, "")
	path := fmt.Sprintf("/api/orders/%d/shipments", lamp.ID)
	steps := func(token string) []string {
		out := []string{}
		for _, event := range getData[dto.ShipmentResponse](t, token, path).Events {
			out = append(out, event.Status+" "+event.Place)
		}
		return out
	}
	require.Equal(t, []string{"picked_up "}, steps(s.buyer))
	address := getOrder(t, s.buyer, lamp.ID).DeliveryAddress
	want := []string{"picked_up ", "in_transit " + address.City, "out_for_delivery " + address.District, "delivered "}
	for i := 2; i <= len(want); i++ {
		require.NoError(t, db.Exec("update shipments set next_step_at = now() where order_id = ?", lamp.ID).Error)
		waitForCondition(t, "the next step", func() bool { return len(steps(s.buyer)) == i })
		require.Equal(t, want[:i], steps(s.owner))
	}
	hasNews := func() bool {
		for _, item := range listNotifications(t, s.buyer).Items {
			if item.Type == entity.NotificationTypeOrderDelivered && item.OrderID == lamp.ID {
				return true
			}
		}
		return false
	}
	waitForCondition(t, "the delivery notification", hasNews)
	require.Equal(t, entity.OrderStatusShipped, getOrder(t, s.buyer, lamp.ID).Status, "the buyer still confirms the receipt")
	requireStatus(t, http.StatusOK, s.buyer, http.MethodPost, fmt.Sprintf("/api/orders/%d/complete", lamp.ID), nil)
	require.Equal(t, want, steps(s.buyer), "the receipt adds no second delivery")
}
