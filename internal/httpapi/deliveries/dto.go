package deliveries

type assignRequest struct {
	OrderID string `json:"order_id"`
}

type assignResponse struct {
	CourierID     int64  `json:"courier_id"`
	OrderID       string `json:"order_id"`
	TransportType string `json:"transport_type"`
	DeadlineISO   string `json:"delivery_deadline"`
}

type unassignRequest struct {
	OrderID string `json:"order_id"`
}

type unassignResponse struct {
	OrderID   string `json:"order_id"`
	Status    string `json:"status"`
	CourierID int64  `json:"courier_id"`
}
