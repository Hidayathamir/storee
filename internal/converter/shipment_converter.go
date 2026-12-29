package converter

import (
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
)

func EntityShipmentToDtoShipmentResponse(shipment entity.Shipment, res *dto.ShipmentResponse) {
	res.ID = shipment.ID
	res.OrderID = shipment.OrderID
	res.Courier = shipment.Courier
	res.Service = shipment.Service
	res.TrackingNumber = shipment.TrackingNumber
	res.Status = shipment.Status
	res.ShippedAt = shipment.ShippedAt
	res.DeliveredAt = shipment.DeliveredAt
	res.CreatedAt = shipment.CreatedAt
	res.UpdatedAt = shipment.UpdatedAt
}

func EntityShipmentEventsToDtoShipmentEvents(events entity.ShipmentEventList) []dto.ShipmentEventResponse {
	out := make([]dto.ShipmentEventResponse, 0, len(events))
	for _, event := range events {
		out = append(out, dto.ShipmentEventResponse{Status: event.Status, Place: event.Place, CreatedAt: event.CreatedAt})
	}
	return out
}
