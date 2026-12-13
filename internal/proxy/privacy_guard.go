package proxy

import "regexp"

var secretPatterns = []*regexp.Regexp{
	regexp.MustCompile(`-----BEGIN .*PRIVATE KEY-----`),
	regexp.MustCompile(`sk-[A-Za-z0-9_-]{20,}`),
	regexp.MustCompile(`sk-ant-[A-Za-z0-9_-]{20,}`),
	regexp.MustCompile(`gh[pousr]_[A-Za-z0-9]{20,}`),
	regexp.MustCompile(`AKIA[0-9A-Z]{16}`),
	regexp.MustCompile(`AIza[0-9A-Za-z_-]{35}`),
	regexp.MustCompile(`(?i)authorization["']?\s*[:=]\s*["']?bearer\s+[A-Za-z0-9._-]{20,}`),
}

// ContainsSecret reports whether payload contains a recognized secret pattern.
func ContainsSecret(payload []byte) bool {
	for _, pattern := range secretPatterns {
		if pattern.Match(payload) {
			return true
		}
	}
	return false
}
