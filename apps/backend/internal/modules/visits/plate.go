package visits

import (
	"regexp"
	"strings"
	"unicode"
)

var readablePlatePattern = regexp.MustCompile(`^([A-Z]{1,2})([0-9]{1,4})([A-Z]{0,3})$`)

// NormalizePlate is the canonical identity used for uniqueness and lookup.
func NormalizePlate(value string) string {
	return strings.ToUpper(strings.Map(func(r rune) rune {
		if r == '-' || unicode.IsSpace(r) {
			return -1
		}
		return r
	}, value))
}

// FormatPlate only separates recognizable civilian plate groups. Keep legacy
// or special formats intact rather than guessing their component boundaries.
func FormatPlate(value string) string {
	normalized := NormalizePlate(value)
	parts := readablePlatePattern.FindStringSubmatch(normalized)
	if parts == nil {
		return strings.ToUpper(strings.TrimSpace(value))
	}
	result := parts[1] + "-" + parts[2]
	if parts[3] != "" {
		result += "-" + parts[3]
	}
	return result
}

func plateSearch(value string) string {
	if normalized := NormalizePlate(value); normalized != "" {
		return normalized
	}
	return value // A query containing only separators must not match every plate.
}
