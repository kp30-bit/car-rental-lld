package managers

import (
	"fmt"
	"rental-system/internal/domain"
	"rental-system/internal/interfaces"
)

var _ interfaces.IPaymentManager = (*PaymentMgr)(nil) //compile time check if PaymentMgr struct satisfies PaymentMgr interface

// PaymentMgr is the strategy context: it runs the shared payment workflow
// and delegates only the channel-specific charge step to a PaymentStrategy.
type PaymentMgr struct {
	payments map[int]*domain.Payment
	factory  *PaymentStrategyFactory
	nextID   int
}

func NewPaymentMgr() *PaymentMgr {
	return &PaymentMgr{
		payments: make(map[int]*domain.Payment),
		factory:  NewPaymentStrategyFactory(),
		nextID:   1,
	}
}

func (pm *PaymentMgr) Pay(method domain.PaymentMethod, booking *domain.Booking) (*domain.Invoice, error) {
	strategy, err := pm.factory.Get(method)
	if err != nil {
		return nil, err
	}

	if err := strategy.Charge(booking); err != nil {
		return nil, fmt.Errorf("payment failed: %w", err)
	}

	txnID := pm.nextTxnID()
	payment := &domain.Payment{
		PaymentId: txnID,
		Amount:    booking.Amount,
		Status:    domain.PaymentDone,
		Method:    strategy.Method(),
	}
	pm.save(payment)

	return &domain.Invoice{
		TxnId:  txnID,
		Days:   booking.Days,
		Amount: booking.Amount,
	}, nil
}

func (pm *PaymentMgr) save(payment *domain.Payment) {
	pm.payments[payment.PaymentId] = payment
}

func (pm *PaymentMgr) nextTxnID() int {
	id := pm.nextID
	pm.nextID++
	return id
}
