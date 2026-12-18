package cache

import "regexp"

var (
	iso8601TimestampPattern = regexp.MustCompile(`\b\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(?:\.\d+)?(?:Z|[+-]\d{2}:\d{2})\b`)
	uuidPattern             = regexp.MustCompile(`\b[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}\b`)
)

// CanonicalizePrompt replaces volatile timestamps and UUIDs with stable markers.
func CanonicalizePrompt(text string) string {
	text = iso8601TimestampPattern.ReplaceAllString(text, "<TIMESTAMP>")
	return uuidPattern.ReplaceAllString(text, "<UUID>")
}
