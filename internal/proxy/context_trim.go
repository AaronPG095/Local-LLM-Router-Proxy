package proxy

import "fmt"

// TrimOversizedContext keeps the beginning and end of text that exceeds maxChars.
func TrimOversizedContext(text string, maxChars int) (string, bool) {
	runes := []rune(text)
	if maxChars <= 0 || len(runes) <= maxChars {
		return text, false
	}

	headLen := maxChars * 40 / 100
	tailLen := maxChars - headLen
	omitted := len(runes) - headLen - tailLen
	trimmed := string(runes[:headLen]) + fmt.Sprintf("\n[... trimmed %d chars ...]\n", omitted) + string(runes[len(runes)-tailLen:])
	return trimmed, true
}
