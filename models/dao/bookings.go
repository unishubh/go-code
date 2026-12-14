package dao

import "sync"

type Booking struct {
	ID          string
	Duration    int // in seconds
	PickupPoint Location
	DropPoint   Location
	CustomerID  string
	PickupTime  int64
	BookingID   string
}

type Location struct {
	Latitude  float64
	Longitude float64
}

var Bookings = make(map[string]Booking)

type BookingAssigment struct {
	Mu       sync.Mutex
	Mappings map[string][]*string
}

var BookingAssigments BookingAssigment
