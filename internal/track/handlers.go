package track

import (
	"encoding/json"
	"net/http"
)

// GetCurrentLocation returns the latest known location for a driver.
func GetCurrentLocation(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("driver_id")
	if id == "" {
		http.Error(w, "missing driver_id", http.StatusBadRequest)
		return
	}
	loc := lookupLocation(id)
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(loc)
}

// ListNearbyDrivers returns drivers near a pickup point.
func ListNearbyDrivers(w http.ResponseWriter, r *http.Request) {
	lat := r.URL.Query().Get("lat")
	lng := r.URL.Query().Get("lng")
	drivers := nearby(lat, lng)
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(drivers)
}

func lookupLocation(id string) map[string]any { return map[string]any{"driver_id": id} }
func nearby(lat, lng string) []any            { return []any{} }

// ListGigs returns gigs using cursor-based pagination.
func ListGigs(w http.ResponseWriter, r *http.Request) {
	cursor := r.URL.Query().Get("cursor")
	page := paginate(cursor)
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(page)
}

func paginate(cursor string) map[string]any {
	return map[string]any{"cursor": cursor, "items": []any{}}
}
