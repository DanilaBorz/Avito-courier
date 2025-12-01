package service

import (
	"testing"
	"time"

	"service-courier/internal/apperr"
	"service-courier/internal/domain"

	"github.com/stretchr/testify/require"
)

func TestDefaultDeliveryFactory_Create_Durations(t *testing.T) {
	f := NewDeliveryFactory()

	now := time.Date(2025, 1, 2, 3, 4, 5, 0, time.UTC)

	tests := []struct {
		name          string
		transportType domain.TransportType
		wantDur       time.Duration
	}{
		{
			name:          "car",
			transportType: domain.TransportCar,
			wantDur:       5 * time.Minute,
		},
		{
			name:          "scooter",
			transportType: domain.TransportScooter,
			wantDur:       15 * time.Minute,
		},
		{
			name:          "on_foot",
			transportType: domain.TransportOnFoot,
			wantDur:       30 * time.Minute,
		},
		{
			name:          "empty transport",
			transportType: "",
			wantDur:       30 * time.Minute,
		},
		{
			name:          "unknown transport",
			transportType: domain.TransportType("bike"),
			wantDur:       30 * time.Minute,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			courier := domain.Courier{
				ID:            42,
				TransportType: tt.transportType,
			}

			d, err := f.Create("ord-1", courier, now)
			require.NoError(t, err)

			require.Equal(t, "ord-1", d.OrderID)
			require.EqualValues(t, 42, d.CourierID)
			require.Equal(t, now.Add(tt.wantDur), d.Deadline)
		})
	}
}

func TestDefaultDeliveryFactory_Create_EmptyOrderID(t *testing.T) {
	f := NewDeliveryFactory()
	now := time.Now()

	courier := domain.Courier{
		ID:            1,
		TransportType: domain.TransportScooter,
	}

	d, err := f.Create("", courier, now)

	require.ErrorIs(t, err, apperr.ErrValidation)
	require.Equal(t, domain.Delivery{}, d)
}
