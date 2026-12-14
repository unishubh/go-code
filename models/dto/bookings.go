package dto

type CreateBookingReq struct {
	PickupPoint Location `json:"pickup_point"`
	DropPoint   Location `json:"drop_point"`
	CustomerID  string   `json:"customer_id"`
	PickupTime  int64    `json:"pickup_time"` // pickup time in epoch
	Duration    int      `json:"duration"`
}

type CreateBookingResp struct {
	BookingID string `json:"booking_id"`
}

type Location struct {
	Latitude  float64
	Longitude float64
}

type GetBookingReq struct {
	BookingID string `json:"booking_id"`
}

type GetBookingResp struct {
	PickupPoint Location `json:"pickup_point"`
	DropPoint   Location `json:"drop_point"`
	CustomerID  string   `json:"customer_id"`
	PickupTime  int64    `json:"pickup_time"` // pickup time in epoch
	Duration    int      `json:"duration"`
	BookingID   string   `json:"booking_id"`
}

type AssignChaufferReq struct {
	BookingID  string `json:"booking_id"`
	ChaufferID string `json:"chauffer_id"`
}

type AssignChaufferResp struct{}
