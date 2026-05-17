package managers

import (
	"fmt"
	"rental-system/internal/domain"
	"rental-system/internal/interfaces"
	"rental-system/internal/usecase"
)

// PaymentStrategyFactory selects a strategy without modifying callers (Open/Closed).
type PaymentStrategyFactory struct {
	strategies map[domain.PaymentMethod]interfaces.PaymentStrategy
}

func NewPaymentStrategyFactory() *PaymentStrategyFactory {
	factory := &PaymentStrategyFactory{
		strategies: make(map[domain.PaymentMethod]interfaces.PaymentStrategy),
	}
	factory.Register(domain.PaymentMethodCard, usecase.NewCardPaymentStrategy())
	factory.Register(domain.PaymentMethodUPI, usecase.NewUPIPaymentStrategy())
	return factory
}

func (f *PaymentStrategyFactory) Register(method domain.PaymentMethod, strategy interfaces.PaymentStrategy) {
	f.strategies[method] = strategy
}

func (f *PaymentStrategyFactory) Get(method domain.PaymentMethod) (interfaces.PaymentStrategy, error) {
	strategy, ok := f.strategies[method]
	if !ok {
		return nil, fmt.Errorf("unsupported payment method: %d", method)
	}
	return strategy, nil
}
