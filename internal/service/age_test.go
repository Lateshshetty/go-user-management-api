package service

import (
	"testing"
	"time"
)

func TestCalculateAge(t *testing.T) {
	today := time.Date(2026, time.June, 12, 0, 0, 0, 0, time.UTC)
	dob := time.Date(2000, time.June, 13, 0, 0, 0, 0, time.UTC)

	age := CalculateAge(dob, today)

	if age != 25 {
		t.Fatalf("expected age 25, got %d", age)
	}
}
