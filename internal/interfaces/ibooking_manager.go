package interfaces

import "rental-system/internal/domain"

type IBookingManager interface {
	CreateBooking(userId, vehicleNo, days int, vtype domain.VehicleType) *domain.Booking
}
