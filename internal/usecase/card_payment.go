package usecase

import (
	"fmt"
	"rental-system/internal/domain"
)

type CardPaymentStrategy struct{}

func NewCardPaymentStrategy() *CardPaymentStrategy {
	return &CardPaymentStrategy{}
}

func (s *CardPaymentStrategy) Method() domain.PaymentMethod {
	return domain.PaymentMethodCard
}

func (s *CardPaymentStrategy) Charge(booking *domain.Booking) error {
	fmt.Printf("charging %d via card\n", booking.Amount)
	return nil
}
