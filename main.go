package main

import (
	"log"
	"net/http"

	"example.com/tracking/internal/track"
)

func main() {
	http.HandleFunc("/current", locations.GetCurrentLocation)
	http.HandleFunc("/nearby", locations.ListNearbyDrivers)
	log.Fatal(http.ListenAndServe(":8080", nil))
}

// route added in this commit
func init() { http.HandleFunc("/gigs", nil) }
