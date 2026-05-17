package interfaces

import "rental-system/internal/domain"

type IBookingManager interface {
	CreateBooking(userID, vehicleNo, days int, vtype domain.VehicleType) *domain.Booking
	GetBooking(bookingID int) (*domain.Booking, bool)
	RemoveBooking(bookingID int)
}
