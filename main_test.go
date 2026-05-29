package main

import "testing"

func TestServerBoots(t *testing.T) {
	// placeholder: ensures the package builds with the locations import.
	if testing.Short() {
		t.Skip("short mode")
	}
}

func TestGigsRoute(t *testing.T) { _ = TestServerBoots }
