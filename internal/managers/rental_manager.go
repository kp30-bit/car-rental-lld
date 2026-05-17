package managers

import (
	"fmt"
	"rental-system/internal/domain"
	"sync"
)

type RentalManager struct {
	BookingMgr     *BookingMgr
	PaymentMgr     *PaymentMgr
	VehicleManager *VehicleManager
	UserManager    *UserManager
}

var Instance *RentalManager
var Singleton sync.Once

func NewRentalManager() *RentalManager {
	Singleton.Do(func() {
		Instance = &RentalManager{
			BookingMgr:     NewBookingMgr(),
			PaymentMgr:     NewPaymentMgr(),
			VehicleManager: NewVehicleManager(),
			UserManager:    NewUserManager(),
		}
	})
	return Instance
}

func (rm *RentalManager) SearchVehicle(vehicleType domain.VehicleType, location domain.Location) []*domain.Vehicle {
	return rm.VehicleManager.SearchVehicles(vehicleType, location)
}

func (rm *RentalManager) CreateBooking(
	userID, vehicleNo, days int,
	vehicleType domain.VehicleType,
	method domain.PaymentMethod,
) (*domain.Booking, *domain.Invoice, error) {
	if rm.UserManager.GetUserById(userID) == nil {
		return nil, nil, fmt.Errorf("user %d not found", userID)
	}

	vehicle, ok := rm.VehicleManager.GetVehicle(vehicleNo)
	if !ok {
		return nil, nil, fmt.Errorf("vehicle %d not found", vehicleNo)
	}
	if vehicle.Status != domain.Available {
		return nil, nil, fmt.Errorf("vehicle %d is not available", vehicleNo)
	}
	if vehicle.Type != vehicleType {
		return nil, nil, fmt.Errorf("vehicle %d is not of type %d", vehicleNo, vehicleType)
	}

	booking := rm.BookingMgr.CreateBooking(userID, vehicleNo, days, vehicleType)

	invoice, err := rm.PaymentMgr.Pay(method, booking)
	if err != nil {
		rm.BookingMgr.RemoveBooking(booking.BookingId)
		return nil, nil, fmt.Errorf("payment failed: %w", err)
	}

	if err := rm.VehicleManager.MarkUnavailable(vehicleNo); err != nil {
		rm.BookingMgr.RemoveBooking(booking.BookingId)
		return nil, nil, err
	}

	return booking, invoice, nil
}

func (rm *RentalManager) SubmitBooking(bookingID int) error {
	booking, ok := rm.BookingMgr.GetBooking(bookingID)
	if !ok {
		return fmt.Errorf("booking %d not found", bookingID)
	}
	if booking.Status == domain.BookingReturned {
		return fmt.Errorf("booking %d already returned", bookingID)
	}

	if err := rm.VehicleManager.MarkAvailable(booking.VehicleNo); err != nil {
		return err
	}

	booking.Status = domain.BookingReturned
	return nil
}
