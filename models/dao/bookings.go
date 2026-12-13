package dao

type Booking struct {
	ID          string
	Duration    int // in seconds
	PickupPoint Location
	DropPoint   Location
	CustomerID  string
	PickupTime  int64
}

type Location struct {
	Latitude  float64
	Longitude float64
}

var Bookings = make(map[string]Booking)
