package track

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGetCurrentLocation(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/current?driver_id=42", nil)
	rec := httptest.NewRecorder()
	GetCurrentLocation(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
}

func TestListNearbyDrivers(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/nearby?lat=1&lng=2", nil)
	rec := httptest.NewRecorder()
	ListNearbyDrivers(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
}

func TestListGigsPagination(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/gigs?cursor=abc", nil)
	rec := httptest.NewRecorder()
	ListGigs(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
}
