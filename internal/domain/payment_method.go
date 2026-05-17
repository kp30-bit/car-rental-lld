package domain

// PaymentMethod identifies which payment algorithm (strategy) to use.
type PaymentMethod int

const (
	PaymentMethodCard PaymentMethod = iota
	PaymentMethodUPI
)
