package ui

import (
	"strings"
	"testing"
	"time"
)

func dateEqual(t time.Time, year int, month time.Month, day int) bool {
	y, m, d := t.Date()
	return y == year && m == month && d == day
}

func TestJalaliDateKnownConversion(t *testing.T) {
	// Nowruz (Persian New Year) 1403 fell on 2024-03-20, a widely
	// documented fixed point — a solid cross-check against a library bug
	// rather than just round-tripping through the same code under test.
	got, err := jalaliDate(1403, 1, 1)
	if err != nil {
		t.Fatalf("jalaliDate(1403, 1, 1) error: %v", err)
	}
	if !dateEqual(got, 2024, time.March, 20) {
		t.Errorf("jalaliDate(1403, 1, 1) = %v, want 2024-03-20", got)
	}
}

func TestGregorianDateRejectsOverflow(t *testing.T) {
	cases := []struct {
		year, month, day int
	}{
		{2026, 13, 1}, // no month 13
		{2026, 2, 30}, // February never has 30 days
		{2026, 0, 15}, // no month 0
		{2026, 1, 0},  // no day 0
	}
	for _, c := range cases {
		if _, err := gregorianDate(c.year, c.month, c.day); err == nil {
			t.Errorf("gregorianDate(%d, %d, %d) expected an error, got nil", c.year, c.month, c.day)
		}
	}
}

func TestJalaliDateRejectsOverflow(t *testing.T) {
	cases := []struct {
		year, month, day int
	}{
		{1405, 13, 1},
		{1405, 1, 32},
		{1405, 0, 1},
	}
	for _, c := range cases {
		if _, err := jalaliDate(c.year, c.month, c.day); err == nil {
			t.Errorf("jalaliDate(%d, %d, %d) expected an error, got nil", c.year, c.month, c.day)
		}
	}
}

func TestParseCalendarDateDisambiguatesByYear(t *testing.T) {
	// 2026-09-08 is unambiguous: no valid Jalali reading near that year
	// range, so it must resolve as Gregorian.
	got, err := parseCalendarDate("2026-09-08")
	if err != nil {
		t.Fatalf("parseCalendarDate(\"2026-09-08\") error: %v", err)
	}
	if !dateEqual(got, 2026, time.September, 8) {
		t.Errorf("parseCalendarDate(\"2026-09-08\") = %v, want 2026-09-08 (Gregorian)", got)
	}

	// 1405-06-17 is a Jalali-shaped year; per the Nowruz fixed point,
	// 1403-01-01 == 2024-03-20, so 1405-01-01 == 2026-03-21 and
	// 1405-06-17 should land in the Gregorian year 2026.
	got, err = parseCalendarDate("1405-06-17")
	if err != nil {
		t.Fatalf("parseCalendarDate(\"1405-06-17\") error: %v", err)
	}
	if got.Year() != 2026 {
		t.Errorf("parseCalendarDate(\"1405-06-17\") = %v, want a date in Gregorian year 2026", got)
	}
}

func TestParseCalendarDateRejectsGarbage(t *testing.T) {
	cases := []string{"not-a-date", "2026-09", "2026-13-40"}
	for _, c := range cases {
		if _, err := parseCalendarDate(c); err == nil {
			t.Errorf("parseCalendarDate(%q) expected an error, got nil", c)
		}
	}
}

func TestFormatJalaliRoundTripsWithJalaliDate(t *testing.T) {
	due, err := jalaliDate(1405, 6, 17)
	if err != nil {
		t.Fatalf("jalaliDate error: %v", err)
	}
	if got, want := formatJalali(due), "1405-06-17"; got != want {
		t.Errorf("formatJalali(jalaliDate(1405, 6, 17)) = %q, want %q", got, want)
	}
}

func TestFormatBothCalendarsIncludesBothLabels(t *testing.T) {
	due, err := gregorianDate(2026, 9, 8)
	if err != nil {
		t.Fatalf("gregorianDate error: %v", err)
	}
	got := formatBothCalendars(due)
	for _, want := range []string{"2026-09-08", "Gregorian", "Jalali"} {
		if !strings.Contains(got, want) {
			t.Errorf("formatBothCalendars() = %q, missing %q", got, want)
		}
	}
}
