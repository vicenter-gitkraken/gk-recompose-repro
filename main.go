package main

import (
	"log"
	"net/http"

	"example.com/tracking/internal/locations"
)

func main() {
	http.HandleFunc("/current", locations.GetCurrentLocation)
	http.HandleFunc("/nearby", locations.ListNearbyDrivers)
	log.Fatal(http.ListenAndServe(":8080", nil))
}
