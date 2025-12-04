package domain

import "time"

type TransportType string

const (
	TransportOnFoot  TransportType = "on_foot"
	TransportScooter TransportType = "scooter"
	TransportCar     TransportType = "car"
)

type Courier struct {
	ID            int64
	Name          string
	Phone         string
	Status        string
	TransportType TransportType
	CreatedAt     time.Time
	UpdatedAt     time.Time
}
