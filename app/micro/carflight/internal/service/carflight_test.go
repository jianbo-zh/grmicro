package service_test

import (
	"slices"
	"testing"
)

func TestGetOptionalFlights(t *testing.T) {
	poiIds := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	start := 5
	end := 5

	isFound := false
	startIndex := slices.Index(poiIds, start)
	if startIndex >= 0 && startIndex+1 < len(poiIds) {
		if slices.Index(poiIds[startIndex+1:], end) > 0 {
			isFound = true
		}
	}

	if !isFound {
		t.Errorf("Expected to find a route from %d to %d, but did not find one", start, end)
	}
	t.Logf("Found a route from %d to %d", start, end)
}
