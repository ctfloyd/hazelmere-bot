package format

import (
	"testing"
	"time"
)

func TestIntUsesThousandsSeparators(t *testing.T) {
	if got := Int(3354099); got != "3,354,099" {
		t.Fatalf("expected separators, got %q", got)
	}
	if got := Int64(6160393395); got != "6,160,393,395" {
		t.Fatalf("expected separators on a large value, got %q", got)
	}
}

func TestPluraliseHandlesNegatives(t *testing.T) {
	if got := Pluralise(-1, "place", "places"); got != "place" {
		t.Fatalf("expected the singular for -1, got %q", got)
	}
	if got := Pluralise(1, "place", "places"); got != "place" {
		t.Fatalf("expected the singular for 1, got %q", got)
	}
	if got := Pluralise(0, "place", "places"); got != "places" {
		t.Fatalf("expected the plural for 0, got %q", got)
	}
	if got := Pluralise(-5, "place", "places"); got != "places" {
		t.Fatalf("expected the plural for -5, got %q", got)
	}
}

func TestList(t *testing.T) {
	cases := []struct {
		items    []string
		expected string
	}{
		{nil, ""},
		{[]string{"a"}, "a"},
		{[]string{"a", "b"}, "a and b"},
		{[]string{"a", "b", "c"}, "a, b and c"},
	}

	for _, test := range cases {
		if got := List(test.items); got != test.expected {
			t.Fatalf("expected %q for %v, got %q", test.expected, test.items, got)
		}
	}
}

func TestOrdinal(t *testing.T) {
	cases := map[int]string{
		1: "1st", 2: "2nd", 3: "3rd", 4: "4th",

		11: "11th", 12: "12th", 13: "13th",
		21: "21st", 22: "22nd", 23: "23rd",
		111: "111th", 112: "112th", 113: "113th",
		101: "101st",
	}

	for value, expected := range cases {
		if got := Ordinal(value); got != expected {
			t.Fatalf("expected %q for %d, got %q", expected, value, got)
		}
	}
}

func TestDuration(t *testing.T) {
	cases := map[time.Duration]string{
		30 * time.Second:             "under a minute",
		5 * time.Minute:              "5 minutes",
		time.Minute:                  "1 minute",
		2 * time.Hour:                "2 hours",
		2*time.Hour + 30*time.Minute: "2 hours and 30 minutes",
		24 * time.Hour:               "1 day",
		12 * 24 * time.Hour:          "12 days",
		3*24*time.Hour + 5*time.Hour: "3 days and 5 hours",
	}

	for d, expected := range cases {
		if got := Duration(d); got != expected {
			t.Fatalf("expected %q for %v, got %q", expected, d, got)
		}
	}
}

func TestDurationClampsNegativeValuesToUnderAMinute(t *testing.T) {
	// A negative duration is not meaningful (it should never reach here in
	// practice; callers are expected to guard against it), but Duration
	// still needs to report something rather than silently misbehaving. It
	// clamps to zero and reports "under a minute", the same as 0.
	cases := []time.Duration{
		-30 * time.Second,
		-time.Minute,
		-24 * time.Hour,
	}

	for _, d := range cases {
		if got := Duration(d); got != "under a minute" {
			t.Fatalf("expected %q for %v, got %q", "under a minute", d, got)
		}
	}
}
