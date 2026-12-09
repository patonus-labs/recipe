package normalize

import (
	"encoding/json"
	"errors"
	"math"
	"testing"
)

func TestMinutesFixtures(t *testing.T) {
	tests := []struct {
		input   any
		minutes int
		ok      bool
	}{
		// Ported from upstream minutes_fixtures.
		{"1 hour 15 mins", 75, true},
		{"1h and 15mins", 75, true},
		{"3h10m", 190, true},
		{"PT2H30M", 150, true},
		{"P0DT1H10M", 70, true},
		{"90", 90, true},
		{"1.5 hours", 90, true},
		{"2 days", 2880, true},
		{"1½ hours", 90, true},
		{"1¾ hours", 105, true},
		{"1¼ hours", 75, true},
		{"1⅔ hours", 100, true},
		{"1 1/2 hours", 90, true},
		{"1 3/4 hours", 105, true},
		{"1 1/4 hours", 75, true},
		{"1 2/3 hours", 100, true},
		{"15 - 20 minutes", 20, true},
		{"15 to 20 minutes", 20, true},
		{"Pá-Pum", 0, false},
		{"PT0M", 0, false},

		// Ported from upstream iso8601_fixtures.
		{"PT1H", 60, true},
		{"PT20M", 20, true},
		{"PT2H10M", 130, true},
		{"PT0H9M30S", 10, true},

		// Upstream returns ints directly for these shapes.
		{90, 90, true},
		{90.9, 90, true},
		{true, 1, true},
		{false, 0, true},
		{json.Number("90"), 90, true},
		{json.Number("90.9"), 90, true},

		// A successful int() conversion bypasses the zero=>None rule.
		{"0", 0, true},
		{"-90", 0, false}, // negative durations are invalid
		{"+90", 90, true},
		{" 90 ", 90, true},
		{"1_000", 1000, true},
		{"١٢٣", 123, true},

		// Regex-path zero results are absent.
		{"0 minutes", 0, false},
		{"PT0S", 0, false},
		{"0 minutes 30 seconds", 0, false},

		// CPython's round is half-to-even; ISO durations use ceil.
		{"2 minutes 30 seconds", 2, true},
		{"3 minutes 30 seconds", 4, true},
		{"9 minutes 30 seconds", 10, true},
		{"PT2M30S", 3, true},
		{"PT3M30S", 4, true},
		{"PT0M30S", 1, true},
		{"PT0.5S", 1, true},
		{"PT90S", 2, true},

		// Unit parsing and regex quirks.
		{"1:30", 90, true},
		{"1:30:30", 60, true},
		{"2 hours 30 minutes 15 seconds", 150, true},
		{"1 hour 0.4 minutes", 60, true},
		{"1 day 0.5 minutes", 1440, true},
		{"2 days 12 hours", 3600, true},
		{"1/2 hour", 30, true},
		{"1/2hours", 30, true},
		{"1 1 / 2 hours", 90, true},
		{"1½h", 90, true},
		{"1 ½ hours", 90, true},
		{"1.5 hours", 90, true},
		{"PT1.5H", 90, true},
		{"PT1,5H", 90, true},
		{"PT1H30.5M", 91, true},
		{"P1D", 1440, true},
		{"P1D2H", 1560, true},
		{"P1M", 1, true}, // no T: falls through to the minute-unit regex
		{"P1W", 0, false},
		{"P1Y", 0, false},
		{"+PT1H", 60, true},
		{"-PT1H", 0, false}, // negative durations are invalid
		{"P1DT", 1440, true},
		{"PT", 0, false},
		{"P", 0, false},
		{"P T", 0, false},
		{"12–15 minutes", 0, false}, // en dash is not a recognized separator

		// Malformed/negative ISO durations are rejected.
		{"P-1DT2H", 0, false},
		{"PT-1H30M", 0, false},
		{"PT-475323H41M52S", 0, false},
		{"P1DT-2H", 0, false},
		{"P1DT2H-", 0, false},

		// isodate's alternative date-time parser. Only the date's
		// day-of-month and the time of day contribute to total_seconds().
		{"P00010101T000000", 1440, true},
		{"P20240101T000000", 1440, true},
		{"P2024001T000000", 1440, true},
		{"P2024W011T000000", 1440, true},
		{"P20240101T12:34:56", 2195, true},
		{"P99991231T235959", 46080, true},
	}

	for _, test := range tests {
		got, ok, err := Minutes(test.input)
		if err != nil {
			t.Errorf("Minutes(%#v): unexpected error: %v", test.input, err)
			continue
		}
		if got != test.minutes || ok != test.ok {
			t.Errorf("Minutes(%#v) = (%d, %v), want (%d, %v)", test.input, got, ok, test.minutes, test.ok)
		}
	}
}

func TestMinutesErrors(t *testing.T) {
	tests := []struct {
		name  string
		input any
		want  error
	}{
		{"nil", nil, ErrElementNotFound},
		{"unsupported type", []string{"1 hour"}, ErrInvalidTime},
		{"nan", math.NaN(), ErrInvalidTime},
		{"inf", math.Inf(1), ErrInvalidTime},
		{"bad fraction", "1 / 2 hour", ErrInvalidFraction},
		{"only unicode fraction", "½ hour", ErrInvalidFraction},
		{"question mark", "1?2 hours", ErrInvalidFraction},
		{"unrecognized fraction format", "1.5.2 hours", ErrInvalidFraction},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, _, err := Minutes(test.input)
			if !errors.Is(err, test.want) {
				t.Fatalf("Minutes(%#v) error = %v, want %v", test.input, err, test.want)
			}
		})
	}
}

func TestFraction(t *testing.T) {
	tests := []struct {
		input string
		want  float64
	}{
		// Upstream test_split_fractions fixture.
		{"3 1 / 2", 3.5},
		{"1 1/2", 1.5},
		{"1 3/4", 1.75},
		{"1/2", 0.5},
		{".5", 0.5},
		{"1.5", 1.5},
		{"1½", 1.5},
		{"½", 0.5},
		{"1 ½", 1.5},
		{"1⅔", 1 + 2.0/3.0},
		{" 1/2 ", 0.5},
	}

	for _, test := range tests {
		got, err := Fraction(test.input)
		if err != nil {
			t.Errorf("Fraction(%q): unexpected error: %v", test.input, err)
			continue
		}
		if math.Abs(got-test.want) > 1e-12 {
			t.Errorf("Fraction(%q) = %v, want %v", test.input, got, test.want)
		}
	}
}

func TestFractionErrors(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{"empty", ""},
		{"text", "abc"},
		{"bad mixed fraction", "1 / 2"},
		{"too many slashes", "1/2/3"},
		{"division by zero", "1/0"},
		{"hex float", "0x1p2"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := Fraction(test.input)
			if !errors.Is(err, ErrInvalidFraction) {
				t.Fatalf("Fraction(%q) error = %v, want ErrInvalidFraction", test.input, err)
			}
		})
	}
}
