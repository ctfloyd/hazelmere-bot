package format

import (
	"fmt"
	"golang.org/x/text/language"
	"golang.org/x/text/message"
	"strings"
	"time"
)

var printer = message.NewPrinter(language.English)

func Int(value int) string {
	return printer.Sprintf("%d", value)
}

func Int64(value int64) string {
	return printer.Sprintf("%d", value)
}

func Pluralise(count int, singular string, plural string) string {
	if count == 1 || count == -1 {
		return singular
	}

	return plural
}

func List(items []string) string {
	switch len(items) {
	case 0:
		return ""
	case 1:
		return items[0]
	case 2:
		return fmt.Sprintf("%s and %s", items[0], items[1])
	default:
		return fmt.Sprintf("%s and %s", strings.Join(items[:len(items)-1], ", "), items[len(items)-1])
	}
}

func Ordinal(value int) string {
	suffix := "th"

	if remainder := value % 100; remainder < 11 || remainder > 13 {
		switch value % 10 {
		case 1:
			suffix = "st"
		case 2:
			suffix = "nd"
		case 3:
			suffix = "rd"
		}
	}

	return Int(value) + suffix
}

func Duration(d time.Duration) string {
	if d < 0 {
		d = 0
	}

	if d < time.Minute {
		return "under a minute"
	}

	days := int(d.Hours()) / 24
	hours := int(d.Hours()) % 24
	minutes := int(d.Minutes()) % 60

	switch {
	case days >= 1:
		if hours == 0 {
			return fmt.Sprintf("%s %s", Int(days), Pluralise(days, "day", "days"))
		}
		return fmt.Sprintf("%s %s and %s %s", Int(days), Pluralise(days, "day", "days"), Int(hours), Pluralise(hours, "hour", "hours"))
	case hours >= 1:
		if minutes == 0 {
			return fmt.Sprintf("%s %s", Int(hours), Pluralise(hours, "hour", "hours"))
		}
		return fmt.Sprintf("%s %s and %s %s", Int(hours), Pluralise(hours, "hour", "hours"), Int(minutes), Pluralise(minutes, "minute", "minutes"))
	default:
		return fmt.Sprintf("%s %s", Int(minutes), Pluralise(minutes, "minute", "minutes"))
	}
}
