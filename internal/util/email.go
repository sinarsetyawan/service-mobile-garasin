package util

import "strings"

// NormalizeEmail trims whitespace and lowercases an email address so lookups
// are case-insensitive regardless of how the client typed it.
func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}
