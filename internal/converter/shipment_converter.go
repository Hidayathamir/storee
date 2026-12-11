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
