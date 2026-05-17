package domain

type Booking struct {
	BookingId int
	VehicleNo int
	Days      int
	Amount    int
	BookedBy  int
	Status    BookingStatus
}

type BookingStatus int

const (
	BookingActive BookingStatus = iota
	BookingReturned
)
