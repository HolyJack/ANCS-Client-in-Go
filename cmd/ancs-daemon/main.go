package main

import (
	"holyjack/ancs-in-go/internal/devicediscovery"
	"log"

	"tinygo.org/x/bluetooth"
)

func main() {
	a := bluetooth.DefaultAdapter
	must("enable BLE adapter", a.Enable())

	discoveryService := devicediscovery.NewAutodiscoveryService(a, "iPhone")

	for device := range discoveryService.Start() {

		ancsService, err := NewANCS(device)
		if err != nil {
			log.Println("Something went wrong with ANCS: ", err)
			device.Disconnect()
			continue
		}

		err = ancsService.Enable()
		if err != nil {
			log.Println("Someting went wrong while enabling ANCS: ", err)
			continue
		}
	}
}

func must(what string, err error) {
	if err != nil {
		log.Fatalf("%s: %s\n", what, err)
	}
}
