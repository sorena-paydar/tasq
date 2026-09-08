package ui

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	ptime "github.com/yaa110/go-persian-calendar"
)

// jalaliYearThreshold disambiguates a bare "YYYY-MM-DD" due-date input
// between the Jalali (Persian/Shamsi) and Gregorian calendars. Jalali
// years for any date in the foreseeable past or future fall well under
// this threshold — the current Jalali year is in the 1400s — while a
// Gregorian year for the same span is always well above it, so a single
// cutoff disambiguates unambiguously for any date a todo app cares about.
const jalaliYearThreshold = 1700

// parseCalendarDate parses "YYYY-MM-DD", accepting either calendar.
// Tasq stores every due date internally as a plain Gregorian time.Time
// (see model.Task.DueDate) regardless of which calendar it was entered
// in — the calendar choice is purely an input/display convenience.
func parseCalendarDate(s string) (time.Time, error) {
	year, month, day, err := splitDateParts(s)
	if err != nil {
		return time.Time{}, err
	}

	// Try the calendar the year's magnitude suggests first, then fall back
	// to the other, so a date that's unambiguous in either calendar is
	// never rejected just because the threshold guessed wrong.
	first, second := gregorianDate, jalaliDate
	if year < jalaliYearThreshold {
		first, second = jalaliDate, gregorianDate
	}
	if t, err := first(year, month, day); err == nil {
		return t, nil
	}
	if t, err := second(year, month, day); err == nil {
		return t, nil
	}
	return time.Time{}, fmt.Errorf("%04d-%02d-%02d isn't a valid date in either calendar", year, month, day)
}

func splitDateParts(s string) (year, month, day int, err error) {
	parts := strings.Split(s, "-")
	if len(parts) != 3 {
		return 0, 0, 0, fmt.Errorf("expected YYYY-MM-DD, got %q", s)
	}
	year, errY := strconv.Atoi(parts[0])
	month, errM := strconv.Atoi(parts[1])
	day, errD := strconv.Atoi(parts[2])
	if errY != nil || errM != nil || errD != nil {
		return 0, 0, 0, fmt.Errorf("expected YYYY-MM-DD, got %q", s)
	}
	return year, month, day, nil
}

// gregorianDate constructs a Gregorian date, rejecting values time.Date
// would otherwise silently normalize (e.g. month 13, day 32).
func gregorianDate(year, month, day int) (time.Time, error) {
	if month < 1 || month > 12 || day < 1 || day > 31 {
		return time.Time{}, fmt.Errorf("invalid Gregorian date %04d-%02d-%02d", year, month, day)
	}
	t := time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.Local)
	if t.Year() != year || int(t.Month()) != month || t.Day() != day {
		return time.Time{}, fmt.Errorf("invalid Gregorian date %04d-%02d-%02d", year, month, day)
	}
	return t, nil
}

// jalaliDate constructs a Jalali (Persian/Shamsi) date and converts it to
// the equivalent Gregorian time.Time, rejecting values ptime.Date would
// otherwise silently normalize.
func jalaliDate(year, month, day int) (time.Time, error) {
	if month < 1 || month > 12 || day < 1 || day > 31 {
		return time.Time{}, fmt.Errorf("invalid Jalali date %04d-%02d-%02d", year, month, day)
	}
	pt := ptime.Date(year, ptime.Month(month), day, 0, 0, 0, 0, time.Local)
	if pt.Year() != year || int(pt.Month()) != month || pt.Day() != day {
		return time.Time{}, fmt.Errorf("invalid Jalali date %04d-%02d-%02d", year, month, day)
	}
	return pt.Time(), nil
}

// formatGregorian renders t as a Gregorian YYYY-MM-DD string.
func formatGregorian(t time.Time) string {
	return t.Format("2006-01-02")
}

// formatJalali renders t (a Gregorian time.Time, tasq's internal storage
// format) as a Jalali YYYY-MM-DD string.
func formatJalali(t time.Time) string {
	pt := ptime.New(t)
	return fmt.Sprintf("%04d-%02d-%02d", pt.Year(), int(pt.Month()), pt.Day())
}

// formatBothCalendars renders t in both calendars for display, e.g.
// "2026-09-08 (Gregorian) · 1405-06-17 (Jalali)".
func formatBothCalendars(t time.Time) string {
	return fmt.Sprintf("%s (Gregorian) · %s (Jalali)", formatGregorian(t), formatJalali(t))
}
