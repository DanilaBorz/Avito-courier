package service

import (
	"time"

	"service-courier/internal/apperr"
	"service-courier/internal/domain"
)

type DeliveryFactory interface {
	Create(orderID string, courier domain.Courier, now time.Time) (domain.Delivery, error)
}

type defaultDeliveryFactory struct{}

func NewDeliveryFactory() DeliveryFactory {
	return defaultDeliveryFactory{}
}

func (f defaultDeliveryFactory) Create(orderID string, courier domain.Courier, now time.Time) (domain.Delivery, error) {
	if orderID == "" {
		return domain.Delivery{}, apperr.ErrValidation
	}

	var deadline time.Time
	switch courier.TransportType {
	case domain.TransportCar:
		deadline = now.Add(5 * time.Minute)
	case domain.TransportScooter:
		deadline = now.Add(15 * time.Minute)
	case domain.TransportOnFoot, "":
		deadline = now.Add(30 * time.Minute)
	default:
		deadline = now.Add(30 * time.Minute)
	}

	return domain.Delivery{
		OrderID:   orderID,
		CourierID: courier.ID,
		Deadline:  deadline,
	}, nil
}
