package managers

import (
	"fmt"
	"rental-system/internal/domain"
	"rental-system/internal/interfaces"
	"sync"
)

type RentalManager struct {
	bookingMgr     interfaces.IBookingManager
	paymentMgr     interfaces.IPaymentManager
	vehicleManager interfaces.IVehicleManager
	userManager    interfaces.IUserManager
}

var Instance *RentalManager
var Singleton sync.Once

func NewRentalManager() *RentalManager {
	return NewRentalManagerWith(
		NewBookingMgr(),
		NewPaymentMgr(),
		NewVehicleManager(),
		NewUserManager(),
	)
}

func NewRentalManagerWith(
	bookingMgr interfaces.IBookingManager,
	paymentMgr interfaces.IPaymentManager,
	vehicleManager interfaces.IVehicleManager,
	userManager interfaces.IUserManager,
) *RentalManager {
	Singleton.Do(func() {
		Instance = &RentalManager{
			bookingMgr:     bookingMgr,
			paymentMgr:     paymentMgr,
			vehicleManager: vehicleManager,
			userManager:    userManager,
		}
	})
	return Instance
}

func (rm *RentalManager) SearchVehicle(vehicleType domain.VehicleType, location domain.Location) []*domain.Vehicle {
	return rm.vehicleManager.SearchVehicles(vehicleType, location)
}

func (rm *RentalManager) CreateBooking(
	userID, vehicleNo, days int,
	vehicleType domain.VehicleType,
	method domain.PaymentMethod,
) (*domain.Booking, *domain.Invoice, error) {
	if rm.userManager.GetUserById(userID) == nil {
		return nil, nil, fmt.Errorf("user %d not found", userID)
	}

	vehicle, ok := rm.vehicleManager.GetVehicle(vehicleNo)
	if !ok {
		return nil, nil, fmt.Errorf("vehicle %d not found", vehicleNo)
	}
	if vehicle.Status != domain.Available {
		return nil, nil, fmt.Errorf("vehicle %d is not available", vehicleNo)
	}
	if vehicle.Type != vehicleType {
		return nil, nil, fmt.Errorf("vehicle %d is not of type %d", vehicleNo, vehicleType)
	}

	booking := rm.bookingMgr.CreateBooking(userID, vehicleNo, days, vehicleType)

	invoice, err := rm.paymentMgr.Pay(method, booking)
	if err != nil {
		rm.bookingMgr.RemoveBooking(booking.BookingId)
		return nil, nil, fmt.Errorf("payment failed: %w", err)
	}

	if err := rm.vehicleManager.MarkUnavailable(vehicleNo); err != nil {
		rm.bookingMgr.RemoveBooking(booking.BookingId)
		return nil, nil, err
	}

	return booking, invoice, nil
}

func (rm *RentalManager) SubmitBooking(bookingID int) error {
	booking, ok := rm.bookingMgr.GetBooking(bookingID)
	if !ok {
		return fmt.Errorf("booking %d not found", bookingID)
	}
	if booking.Status == domain.BookingReturned {
		return fmt.Errorf("booking %d already returned", bookingID)
	}

	if err := rm.vehicleManager.MarkAvailable(booking.VehicleNo); err != nil {
		return err
	}

	booking.Status = domain.BookingReturned
	return nil
}
