package core

import (
	"testing"
)

func TestFormatPublicKey(t *testing.T) {
	tests := map[string]string{
		"ssv2test_public_key": "<secret_share_key>ssv2test_public_key</secret_share_key>",
		"":                    "<secret_share_key></secret_share_key>",
		"ssv2key_!@#$%^&*()":  "<secret_share_key>ssv2key_!@#$%^&*()</secret_share_key>",
	}
	for key, expected := range tests {
		if result := FormatPublicKey(key); result != expected {
			t.Errorf("FormatPublicKey(%q): expected %q, got %q", key, expected, result)
		}
	}
}

func TestFormatSecret(t *testing.T) {
	// Test case 1: Basic formatting
	secret := []byte("test_secret")
	expected := "<secret_share_secret>test_secret</secret_share_secret>"
	result := FormatSecret(secret)
	if result != expected {
		t.Errorf("Test 1 failed: Expected '%s', got '%s'", expected, result)
	}

	// Test case 2: Empty secret
	emptySecret := []byte("")
	expectedEmpty := "<secret_share_secret></secret_share_secret>"
	resultEmpty := FormatSecret(emptySecret)
	if resultEmpty != expectedEmpty {
		t.Errorf("Test 2 failed: Expected '%s', got '%s'", expectedEmpty, resultEmpty)
	}

	// Test case 3: Secret with special characters
	specialSecret := []byte("secret_with_special_chars_!@#$%^&*()")
	expectedSpecial := "<secret_share_secret>secret_with_special_chars_!@#$%^&*()</secret_share_secret>"
	resultSpecial := FormatSecret(specialSecret)
	if resultSpecial != expectedSpecial {
		t.Errorf("Test 3 failed: Expected '%s', got '%s'", expectedSpecial, resultSpecial)
	}
}
