package repositories

import (
	"context"
	"testing"

	"go-code/models/dao"
)

func TestCreateBooking(t *testing.T) {
	repo := NewRepository()

	testCases := []struct {
		name    string
		booking dao.Booking
	}{
		{
			name:    "blank",
			booking: dao.Booking{},
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			bookingID, err := repo.CreateBooking(context.Background(), &testCase.booking)
			if err != nil {
				t.Error(err)
			} else {
				if bookingID == "" {
					t.Fatal("booking ID shuld be no empty")
				}
			}
		})
	}
}
