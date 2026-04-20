package sanitizer

import "github.com/microcosm-cc/bluemonday"

// StrictPolicy strips all HTML tags and attributes, leaving only plain text.
// Use this for free-text fields that must never contain markup (names, addresses, descriptions).
var StrictPolicy = bluemonday.StrictPolicy()

// SanitizeStrict returns the input string with all HTML stripped.
func SanitizeStrict(s string) string {
	return StrictPolicy.Sanitize(s)
}
