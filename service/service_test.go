package service

import (
	"context"
	"net/http"
	"testing"

	"go-code/exceptions"
	"go-code/mocks"
	"go-code/models/dao"
	"go-code/models/dto"

	"go.uber.org/mock/gomock"
)

func TestCreateBooking(t *testing.T) {
	testCases := []struct {
		name             string
		booking          *dto.CreateBookingReq
		expectedResponse *dto.CreateBookingResp
		mockBookingID    string
		expectedError    error
	}{
		{
			name:             "empty booking request",
			booking:          &dto.CreateBookingReq{},
			mockBookingID:    "",
			expectedResponse: nil,
			expectedError:    exceptions.GenerateNewServerError(exceptions.InvalidRequestStruct, nil, "", http.StatusBadRequest),
		},
		{
			name:             "valid booking request",
			booking:          &dto.CreateBookingReq{},
			mockBookingID:    "string",
			expectedResponse: &dto.CreateBookingResp{BookingID: "string"},
			expectedError:    nil,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			mockRepo := mocks.NewMockDBCalls(ctrl)

			svc := NewService(mockRepo, "test-service")
			mockRepo.EXPECT().CreateBooking(gomock.Any(), gomock.Any()).Return(tc.mockBookingID, tc.expectedError)
			resp, err := svc.CreateBooking(
				context.Background(),
				tc.booking,
			)

			if tc.expectedError != nil {
				if err == nil {
					t.Fatal("error should not be nil")
				}
			}

			if tc.expectedError == nil {
				if err != nil {
					t.Fatal("error should be nil")
				}

				if resp == nil {
					t.Fatal("response should be non nil")
				}

				if resp.BookingID == "" {
					t.Fatal("bookingID should be an empty string")
				}
			}
		})
	}
}

func TestGetBooking(t *testing.T) {
	testCases := []struct {
		name            string
		expectedReq     *dto.GetBookingReq
		bookingId       string
		expectedError   error
		expecteResponse *dto.GetBookingResp
		expectedDBResp  *dao.Booking
	}{
		{
			name:            "empty bookingID",
			expectedReq:     &dto.GetBookingReq{},
			expecteResponse: nil,
			expectedError:   exceptions.GenerateNewServerError(exceptions.InvalidRequestStruct, nil, "invalid request", http.StatusBadRequest),
		},
		{
			name:            "bookingID not found",
			bookingId:       "string",
			expectedReq:     &dto.GetBookingReq{BookingID: "string"},
			expecteResponse: nil,
			expectedError:   exceptions.GenerateNewServerError(exceptions.DBRecordNotFoundError, nil, "", http.StatusNotFound),
		},
		{
			name:            "happy case",
			bookingId:       "string",
			expectedReq:     &dto.GetBookingReq{BookingID: "string"},
			expecteResponse: &dto.GetBookingResp{},
			expectedDBResp:  &dao.Booking{},
			expectedError:   nil,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			mockRepo := mocks.NewMockDBCalls(ctrl)

			svc := NewService(mockRepo, "test-service")
			if tc.bookingId != "" {
				mockRepo.EXPECT().Get(gomock.Any(), gomock.Any()).Return(tc.expectedDBResp, tc.expectedError)
			}
			resp, err := svc.GetBooking(
				context.Background(),
				tc.expectedReq,
			)

			if tc.expectedError != nil {
				if err == nil {
					t.Fatal("error should not be nil")
				}
			}

			if tc.expectedError == nil {
				if err != nil {
					t.Fatal("error should be nil")
				}

				if resp == nil {
					t.Fatal("response should be non nil")
				}
			}
		})
	}
}
