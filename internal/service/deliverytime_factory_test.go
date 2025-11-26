package service

import (
	"testing"
	"time"

	"service-courier/internal/apperr"
	"service-courier/internal/domain"
)

func TestNewDeliveryFactory_ReturnsDefaultImplementation(t *testing.T) {
	f := NewDeliveryFactory()
	if f == nil {
		t.Fatal("NewDeliveryFactory returned nil")
	}

	if _, ok := f.(defaultDeliveryFactory); !ok {
		t.Fatalf("NewDeliveryFactory returned unexpected type %T, want defaultDeliveryFactory", f)
	}
}

func TestDefaultDeliveryFactory_Create_EmptyOrderID(t *testing.T) {
	f := NewDeliveryFactory()

	courier := domain.Courier{
		ID:            123,
		TransportType: domain.TransportCar,
	}

	_, err := f.Create("", courier, time.Now())
	if err == nil {
		t.Fatal("expected error for empty orderID, got nil")
	}
	if err != apperr.ErrValidation {
		t.Fatalf("expected ErrValidation, got %v", err)
	}
}

func TestDefaultDeliveryFactory_Create_TransportCar_5Minutes(t *testing.T) {
	f := NewDeliveryFactory()

	base := time.Date(2025, 1, 1, 10, 0, 0, 0, time.UTC)

	courier := domain.Courier{
		ID:            1,
		TransportType: domain.TransportCar,
	}

	d, err := f.Create("order-car", courier, base)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if d.OrderID != "order-car" {
		t.Fatalf("unexpected OrderID: %q", d.OrderID)
	}
	if d.CourierID != courier.ID {
		t.Fatalf("unexpected CourierID: %d", d.CourierID)
	}

	wantDeadline := base.Add(5 * time.Minute)
	if !d.Deadline.Equal(wantDeadline) {
		t.Fatalf("unexpected deadline: got %v, want %v", d.Deadline, wantDeadline)
	}
}

func TestDefaultDeliveryFactory_Create_TransportScooter_15Minutes(t *testing.T) {
	f := NewDeliveryFactory()

	base := time.Date(2025, 1, 1, 10, 0, 0, 0, time.UTC)

	courier := domain.Courier{
		ID:            2,
		TransportType: domain.TransportScooter,
	}

	d, err := f.Create("order-scooter", courier, base)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantDeadline := base.Add(15 * time.Minute)
	if !d.Deadline.Equal(wantDeadline) {
		t.Fatalf("unexpected deadline: got %v, want %v", d.Deadline, wantDeadline)
	}
}

func TestDefaultDeliveryFactory_Create_TransportOnFoot_30Minutes(t *testing.T) {
	f := NewDeliveryFactory()

	base := time.Date(2025, 1, 1, 10, 0, 0, 0, time.UTC)

	courier := domain.Courier{
		ID:            3,
		TransportType: domain.TransportOnFoot,
	}

	d, err := f.Create("order-foot", courier, base)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantDeadline := base.Add(30 * time.Minute)
	if !d.Deadline.Equal(wantDeadline) {
		t.Fatalf("unexpected deadline: got %v, want %v", d.Deadline, wantDeadline)
	}
}

func TestDefaultDeliveryFactory_Create_EmptyTransport_30Minutes(t *testing.T) {
	f := NewDeliveryFactory()

	base := time.Date(2025, 1, 1, 10, 0, 0, 0, time.UTC)

	courier := domain.Courier{
		ID:            4,
		TransportType: "",
	}

	d, err := f.Create("order-empty", courier, base)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantDeadline := base.Add(30 * time.Minute)
	if !d.Deadline.Equal(wantDeadline) {
		t.Fatalf("unexpected deadline: got %v, want %v", d.Deadline, wantDeadline)
	}
}

func TestDefaultDeliveryFactory_Create_UnknownTransport_Default30Minutes(t *testing.T) {
	f := NewDeliveryFactory()

	base := time.Date(2025, 1, 1, 10, 0, 0, 0, time.UTC)

	courier := domain.Courier{
		ID:            5,
		TransportType: "rocket",
	}

	d, err := f.Create("order-unknown", courier, base)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantDeadline := base.Add(30 * time.Minute)
	if !d.Deadline.Equal(wantDeadline) {
		t.Fatalf("unexpected deadline: got %v, want %v", d.Deadline, wantDeadline)
	}
}
