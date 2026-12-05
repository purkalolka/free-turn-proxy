package logx

import (
	"strings"
	"testing"
)

func TestRedactDiagnosticSecrets(t *testing.T) {
	input := `network timeout: https://example.test/join/private-invite
Authorization: Bearer account-secret
Cookie: name=session-secret; another=second-secret
{"access_token":"token-secret"} freeturn://config-secret turn:turn-secret`
	result := Redact(input)
	for _, secret := range []string{"private-invite", "account-secret", "session-secret", "second-secret", "token-secret", "config-secret", "turn-secret"} {
		if strings.Contains(result, secret) {
			t.Errorf("diagnostic contains synthetic secret %q", secret)
		}
	}
	if !strings.Contains(result, "network timeout") {
		t.Error("diagnostic lost the error category")
	}
}
