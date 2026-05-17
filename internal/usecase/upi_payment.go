package usecase

import (
	"fmt"
	"rental-system/internal/domain"
)

type UPIPaymentStrategy struct{}

func NewUPIPaymentStrategy() *UPIPaymentStrategy {
	return &UPIPaymentStrategy{}
}

func (s *UPIPaymentStrategy) Method() domain.PaymentMethod {
	return domain.PaymentMethodUPI
}

func (s *UPIPaymentStrategy) Charge(booking *domain.Booking) error {
	fmt.Printf("charging %d via UPI\n", booking.Amount)
	return nil
}
