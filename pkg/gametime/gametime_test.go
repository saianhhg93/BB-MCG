// Unit tests for canonical ICT timezone calendar helpers.
package gametime

import (
	"testing"
	"time"
)

func TestICTBoundaries(t *testing.T) {
	utcLate := time.Date(2026, 6, 14, 18, 30, 0, 0, time.UTC)
	if got := DayKey(utcLate); got != "2026-06-15" {
		t.Fatalf("expected 2026-06-15 in ICT, got %s", got)
	}
	if got := CompactDayKey(utcLate); got != "20260615" {
		t.Fatalf("expected 20260615 in ICT, got %s", got)
	}
	if got := MonthKey(utcLate); got != "2026-06" {
		t.Fatalf("expected 2026-06, got %s", got)
	}
	if got := ISOWeekKey(utcLate); got != "2026-W25" {
		t.Fatalf("expected 2026-W25 on ICT Monday 01:30, got %s", got)
	}
	mon := StartOfWeekMonday(utcLate)
	if mon.Year() != 2026 || mon.Month() != 6 || mon.Day() != 15 || mon.Location() != ICT {
		t.Fatalf("unexpected StartOfWeekMonday: %v", mon)
	}
	nextMon := NextWeekMonday(utcLate)
	if nextMon.Day() != 22 || nextMon.Location() != ICT {
		t.Fatalf("unexpected NextWeekMonday: %v", nextMon)
	}
	if got := CycleDayMDW(utcLate); got != "5|15|1" {
		t.Fatalf("expected 5|15|1, got %s", got)
	}
}
