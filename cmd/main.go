package main

import (
	"fmt"
	"log"

	"rental-system/internal/domain"
	"rental-system/internal/managers"
)

func main() {
	rental := managers.NewRentalManager()
	seedData(rental)

	location := domain.Location{PinCode: 560001}

	fmt.Println("=== Search vehicles (two-wheeler @ 560001) ===")
	vehicles := rental.SearchVehicle(domain.TwoWheeler, location)
	printVehicles(vehicles)

	if len(vehicles) == 0 {
		log.Fatal("no vehicles available for demo")
	}

	selected := vehicles[0]
	days := 3
	userID := 1

	fmt.Printf("\n=== Create booking + pay (user=%d, vehicle=%d, days=%d, card) ===\n",
		userID, selected.VehicleNo, days)
	booking, invoice, err := rental.CreateBooking(userID, selected.VehicleNo, days, domain.TwoWheeler, domain.PaymentMethodCard)
	if err != nil {
		log.Fatalf("create booking: %v", err)
	}
	fmt.Printf("booking created: id=%d amount=%d\n", booking.BookingId, booking.Amount)
	fmt.Printf("payment successful: txn=%d amount=%d days=%d\n", invoice.TxnId, invoice.Amount, invoice.Days)

	fmt.Println("\n=== Search while rented (vehicle should be unavailable) ===")
	rented := rental.SearchVehicle(domain.TwoWheeler, location)
	printVehicles(rented)

	fmt.Printf("\n=== Submit booking — return car (booking=%d) ===\n", booking.BookingId)
	if err := rental.SubmitBooking(booking.BookingId); err != nil {
		log.Fatalf("submit booking: %v", err)
	}
	fmt.Println("vehicle returned successfully")

	fmt.Println("\n=== Search after return (vehicle should be available again) ===")
	availableAgain := rental.SearchVehicle(domain.TwoWheeler, location)
	printVehicles(availableAgain)
}

func seedData(rental *managers.RentalManager) {
	rental.UserManager.AddUser(&domain.Users{UserId: 1, Name: 101})

	rental.VehicleManager.AddVehicle(&domain.Vehicle{
		VehicleNo: 101,
		Type:      domain.TwoWheeler,
		Status:    domain.Available,
		Location:  domain.Location{PinCode: 560001},
	})
	rental.VehicleManager.AddVehicle(&domain.Vehicle{
		VehicleNo: 102,
		Type:      domain.FourWheeler,
		Status:    domain.Available,
		Location:  domain.Location{PinCode: 560001},
	})
	rental.VehicleManager.AddVehicle(&domain.Vehicle{
		VehicleNo: 201,
		Type:      domain.TwoWheeler,
		Status:    domain.Available,
		Location:  domain.Location{PinCode: 110001},
	})
}

func printVehicles(vehicles []*domain.Vehicle) {
	if len(vehicles) == 0 {
		fmt.Println("no vehicles found")
		return
	}
	for _, v := range vehicles {
		fmt.Printf("  vehicle=%d type=%d pin=%d status=%d\n",
			v.VehicleNo, v.Type, v.Location.PinCode, v.Status)
	}
}
