package interfaces

import "rental-system/internal/domain"

type IVehicleManager interface {
	AddVehicle(vehicle *domain.Vehicle)
	GetVehicle(vehicleNo int) (*domain.Vehicle, bool)
	SearchVehicles(vehicleType domain.VehicleType, loc domain.Location) []*domain.Vehicle
	MarkUnavailable(vehicleNo int) error
	MarkAvailable(vehicleNo int) error
}
