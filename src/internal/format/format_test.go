package format

import "testing"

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
