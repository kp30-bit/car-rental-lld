package domain

type Payment struct {
	PaymentId int
	Amount    int
	Status    PaymentStatus
	Method    PaymentMethod
}

type PaymentStatus int

const (
	PaymentDone PaymentStatus = iota
	PaymentInProgress
	PaymentCancelled
)
