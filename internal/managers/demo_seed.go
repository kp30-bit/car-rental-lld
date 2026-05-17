package managers

import "rental-system/internal/domain"

// SeedDemoData populates users and vehicles for the demo in cmd/main.
// Setup is not part of the rental client API (SearchVehicle, CreateBooking, SubmitBooking).
func SeedDemoData(rm *RentalManager) {
	rm.userManager.AddUser(&domain.Users{UserId: 1, Name: 101})

	rm.vehicleManager.AddVehicle(&domain.Vehicle{
		VehicleNo: 101,
		Type:      domain.TwoWheeler,
		Status:    domain.Available,
		Location:  domain.Location{PinCode: 560001},
	})
	rm.vehicleManager.AddVehicle(&domain.Vehicle{
		VehicleNo: 102,
		Type:      domain.FourWheeler,
		Status:    domain.Available,
		Location:  domain.Location{PinCode: 560001},
	})
	rm.vehicleManager.AddVehicle(&domain.Vehicle{
		VehicleNo: 201,
		Type:      domain.TwoWheeler,
		Status:    domain.Available,
		Location:  domain.Location{PinCode: 110001},
	})
}
