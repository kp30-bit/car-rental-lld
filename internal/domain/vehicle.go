package domain

type Vehicle struct {
	VehicleNo int
	Type      VehicleType
	Status    Status
	Location  Location
}

type VehicleType int

const (
	TwoWheeler VehicleType = iota + 1
	FourWheeler
)

type Status int

const (
	Available Status = iota + 1
	Unavailable
)
