package logx

import "regexp"

var (
	privateURL   = regexp.MustCompile(`(?i)(?:https?://|freeturn://|turns?:)[^\s<>"']+`)
	secretHeader = regexp.MustCompile(`(?im)\b(authorization|proxy-authorization|cookie|set-cookie)\s*[:=][^\r\n]*`)
	secretField  = regexp.MustCompile(`(?i)("?(?:access_token|auth_token|session_key|turn_password|turn_username|privatekey|credential|obf-key)"?\s*[:=]\s*)(?:"[^"]*"|[^\s,;}]+)`)
)

// Redact removes private URLs and explicit credential fields before forwarding diagnostic text.
func Redact(message string) string {
	message = secretHeader.ReplaceAllString(message, "$1: [redacted]")
	message = secretField.ReplaceAllString(message, "${1}[redacted]")
	return privateURL.ReplaceAllString(message, "[URL]")
}
