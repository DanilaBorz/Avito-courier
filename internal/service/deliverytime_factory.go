package service

import (
	"time"

	"service-courier/internal/apperr"
	"service-courier/internal/domain"
)

//go:generate mockery --name=DeliveryFactory --output=./mocks --outpkg=mocks --filename=MockDeliveryFactory.go --structname=MockDeliveryFactory

type DeliveryFactory interface {
	Create(orderID string, courier domain.Courier, now time.Time) (domain.Delivery, error)
}

type defaultDeliveryFactory struct{}

func NewDeliveryFactory() DeliveryFactory {
	return defaultDeliveryFactory{}
}

const defaultDeliveryDuration = 30 * time.Minute

var deliveryDurations = map[domain.TransportType]time.Duration{
	domain.TransportCar:     5 * time.Minute,
	domain.TransportScooter: 15 * time.Minute,
	domain.TransportOnFoot:  defaultDeliveryDuration,
	"":                      defaultDeliveryDuration,
}

func (f defaultDeliveryFactory) Create(orderID string, courier domain.Courier, now time.Time) (domain.Delivery, error) {
	if orderID == "" {
		return domain.Delivery{}, apperr.ErrValidation
	}

	dur, ok := deliveryDurations[courier.TransportType]
	if !ok {
		dur = defaultDeliveryDuration
	}

	deadline := now.Add(dur)

	return domain.Delivery{
		OrderID:   orderID,
		CourierID: courier.ID,
		Deadline:  deadline,
	}, nil
}
