package managers

import (
	"fmt"
	"rental-system/internal/domain"
	"rental-system/internal/interfaces"
)

var _ interfaces.IVehicleManager = (*VehicleManager)(nil) //compile time check if VehicleManager struct satisfies VehicleManager interface

type VehicleManager struct {
	VehicleMap map[int]*domain.Vehicle
}

func NewVehicleManager() *VehicleManager {
	return &VehicleManager{
		VehicleMap: make(map[int]*domain.Vehicle),
	}
}

func (vm *VehicleManager) AddVehicle(vehicle *domain.Vehicle) {
	vm.VehicleMap[vehicle.VehicleNo] = vehicle
}

func (vm *VehicleManager) GetVehicle(vehicleNo int) (*domain.Vehicle, bool) {
	vehicle, ok := vm.VehicleMap[vehicleNo]
	return vehicle, ok
}

func (vm *VehicleManager) MarkUnavailable(vehicleNo int) error {
	vehicle, ok := vm.GetVehicle(vehicleNo)
	if !ok {
		return fmt.Errorf("vehicle %d not found", vehicleNo)
	}
	vehicle.Status = domain.Unavailable
	return nil
}

func (vm *VehicleManager) MarkAvailable(vehicleNo int) error {
	vehicle, ok := vm.GetVehicle(vehicleNo)
	if !ok {
		return fmt.Errorf("vehicle %d not found", vehicleNo)
	}
	vehicle.Status = domain.Available
	return nil
}

func (vm *VehicleManager) SearchVehicles(vehicleType domain.VehicleType, loc domain.Location) []*domain.Vehicle {
	var vehicles []*domain.Vehicle
	for _, vehicle := range vm.VehicleMap {
		if vehicle.Status == domain.Available && vehicle.Location == loc && vehicleType == vehicle.Type {
			vehicles = append(vehicles, vehicle)
		}
	}
	return vehicles
}
