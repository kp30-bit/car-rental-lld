package interfaces

import "rental-system/internal/domain"

// PaymentStrategy encapsulates only the part that varies per payment channel.
// Shared steps (invoice, persistence, txn id) belong in the context (PaymentMgr).
type PaymentStrategy interface {
	Method() domain.PaymentMethod
	Charge(booking *domain.Booking) error
}
