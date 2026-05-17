package interfaces

import "rental-system/internal/domain"

type IVehicleManager interface {
	SearchVehicles(vehicleType domain.VehicleType, loc domain.Location) []*domain.Vehicle
}
