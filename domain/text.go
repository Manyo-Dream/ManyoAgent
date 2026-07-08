package domain

// TruncateRunes truncates s to maxLen runes, appending "..." if truncated.
func TruncateRunes(s string, maxLen int) string {
	runes := []rune(s)
	if len(runes) <= maxLen {
		return s
	}
	return string(runes[:maxLen]) + "..."
}
