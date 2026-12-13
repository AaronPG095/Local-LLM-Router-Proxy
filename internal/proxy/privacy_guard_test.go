package proxy

import "testing"

func TestContainsSecret(t *testing.T) {
	for _, secret := range []string{
		"-----BEGIN RSA PRIVATE KEY-----",
		"sk-123456789012345678901234",
		"sk-ant-123456789012345678901234",
		"ghp_12345678901234567890",
		"gho_12345678901234567890",
		"ghu_12345678901234567890",
		"ghs_12345678901234567890",
		"ghr_12345678901234567890",
		"AKIA1234567890ABCDEF",
		"AIza12345678901234567890123456789012345",
		`{"authorization":"Bearer abcdefghijklmnopqrstuvwxyz"}`,
	} {
		if !ContainsSecret([]byte(secret)) {
			t.Errorf("ContainsSecret(%q) = false, want true", secret)
		}
	}

	for _, ordinary := range []string{
		"fmt.Println(\"hello world\")",
		"Please summarize this paragraph about routing.",
		"Authorization is checked before the request is sent.",
		"sk-short",
	} {
		if ContainsSecret([]byte(ordinary)) {
			t.Errorf("ContainsSecret(%q) = true, want false", ordinary)
		}
	}
}
