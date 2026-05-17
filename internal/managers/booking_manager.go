package managers

import (
	"rental-system/internal/domain"
	"rental-system/internal/interfaces"
)

var _ interfaces.IBookingManager = (*BookingMgr)(nil)

type BookingMgr struct {
	BookingMap map[int]*domain.Booking
}

func NewBookingMgr() *BookingMgr {
	return &BookingMgr{
		BookingMap: make(map[int]*domain.Booking),
	}
}

func (bm *BookingMgr) CreateBooking(userId, vehicleNo, days int, vtype domain.VehicleType) *domain.Booking {
	booking := &domain.Booking{
		BookingId: GetBookingId(),
		VehicleNo: vehicleNo,
		Amount:    int(vtype) * days * 100,
		Days:      days,
		BookedBy:  userId,
		Status:    domain.BookingActive,
	}
	bm.BookingMap[booking.BookingId] = booking
	return booking
}

func (bm *BookingMgr) GetBooking(bookingID int) (*domain.Booking, bool) {
	booking, ok := bm.BookingMap[bookingID]
	return booking, ok
}

func (bm *BookingMgr) RemoveBooking(bookingID int) {
	delete(bm.BookingMap, bookingID)
}

var Id = 1

func GetBookingId() int {
	currId := Id
	Id++
	return currId
}
