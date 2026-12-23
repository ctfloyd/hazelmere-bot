package group_celebration

import "testing"

func TestThemeForMatchesWholeWordsOnly(t *testing.T) {
	cases := []struct {
		name  string
		text  string
		theme string
	}{
		{"pimp keyword", "pimps", "pimp"},
		{"shrimp keyword, the real PIMPSHRIMP theme word", "shrimp", "pimp"},
		{"mackerel is not mack, and matches no other pack", "Mackerel Crew", "generic"},
		{"player is too generic to be a pimp signal", "Player Alliance", "generic"},
		{"nautical pack still resolves", "Nautical Knights", "nautical"},
		{"nautical pack still resolves a pluralised keyword", "WE ARE PIRATES", "nautical"},
		{"food pack still resolves", "Chef's Kitchen", "food"},
		{"space pack still resolves", "Cosmic Rangers", "space"},
		{"animal pack still resolves", "Wolf Pack", "animal"},
		{"unknown theme falls back to generic", "Sprockets", "generic"},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			if got := themeFor(test.text).name; got != test.theme {
				t.Fatalf("expected %q for %q, got %q", test.theme, test.text, got)
			}
		})
	}
}

func TestThemeForMedievalStillMatches(t *testing.T) {
	if got := themeFor("Round Table Society").name; got != "medieval" {
		t.Fatalf("expected the medieval pack for a multi-word keyword, got %q", got)
	}
	if got := themeFor("Dragon Slayers").name; got != "medieval" {
		t.Fatalf("expected the medieval pack, got %q", got)
	}
}

func TestThemeForAmbiguousNamesPickFirstMatchingPackInOrder(t *testing.T) {
	// "Hustle Kings" contains both "hustle" (pimp) and "king" (medieval) as
	// whole words. Neither reading is wrong, so themeFor resolves the
	// ambiguity deterministically by returning the first pack in `themes`
	// whose keyword matches — medieval comes before pimp in that slice, so
	// medieval wins here. This test documents that choice rather than
	// claiming it is the only sensible one.
	if got := themeFor("Hustle Kings").name; got != "medieval" {
		t.Fatalf("expected the first-matching pack (medieval) for an ambiguous name, got %q", got)
	}
}

func TestThemeForEmptyThemeIsGeneric(t *testing.T) {
	if got := themeFor("").name; got != "generic" {
		t.Fatalf("expected generic for an empty theme, got %q", got)
	}
	if got := themeFor("   ").name; got != "generic" {
		t.Fatalf("expected generic for a blank theme, got %q", got)
	}
}
