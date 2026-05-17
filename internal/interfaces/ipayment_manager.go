package interfaces

import "rental-system/internal/domain"

type IPaymentManager interface {
	Pay(method domain.PaymentMethod, booking *domain.Booking) (*domain.Invoice, error)
}
