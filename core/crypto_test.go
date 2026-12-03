package core

import (
	"bytes"
	"encoding/base64"
	"errors"
	"strings"
	"testing"
)

func TestEncryptDecryptV2(t *testing.T) {
	privateKey, err := GenerateKeyPairV2()
	if err != nil {
		t.Fatalf("Failed to generate key pair: %v", err)
	}

	for _, secret := range [][]byte{
		[]byte("This is a test secret message"),
		{},
		bytes.Repeat([]byte("x"), 10000),
	} {
		encrypted, err := EncryptV2(privateKey.PublicKey(), secret)
		if err != nil {
			t.Fatalf("Failed to encrypt: %v", err)
		}
		if !bytes.HasPrefix(encrypted, []byte("ssv2")) {
			t.Errorf("Encrypted data should start with 'ssv2', got %q", encrypted[:4])
		}

		decrypted, err := DecryptV2(privateKey, encrypted)
		if err != nil {
			t.Fatalf("Failed to decrypt: %v", err)
		}
		if !bytes.Equal(decrypted, secret) {
			t.Errorf("Decrypted data does not match original")
		}
	}
}

func TestEncryptV2IsRandomized(t *testing.T) {
	privateKey, _ := GenerateKeyPairV2()
	a, _ := EncryptV2(privateKey.PublicKey(), []byte("same"))
	b, _ := EncryptV2(privateKey.PublicKey(), []byte("same"))
	if bytes.Equal(a, b) {
		t.Error("Encrypting the same secret twice should give different ciphertexts")
	}
}

func TestDecryptV2WrongKey(t *testing.T) {
	privateKey, _ := GenerateKeyPairV2()
	otherKey, _ := GenerateKeyPairV2()
	encrypted, _ := EncryptV2(privateKey.PublicKey(), []byte("secret"))

	if _, err := DecryptV2(otherKey, encrypted); err == nil {
		t.Error("Decrypting with the wrong key should fail")
	}
}

func TestDecryptV2Tampered(t *testing.T) {
	privateKey, _ := GenerateKeyPairV2()
	encrypted, _ := EncryptV2(privateKey.PublicKey(), []byte("secret"))

	// Flip a bit in the KEM ciphertext, and separately in the AES-GCM ciphertext
	for _, pos := range []int{10, len(encrypted) - 1} {
		tampered := bytes.Clone(encrypted)
		tampered[pos] ^= 0x01
		if _, err := DecryptV2(privateKey, tampered); err == nil {
			t.Errorf("Decrypting data tampered at byte %d should fail", pos)
		}
	}
}

func TestDecryptV2Versions(t *testing.T) {
	privateKey, _ := GenerateKeyPairV2()

	tests := []struct {
		name string
		data []byte
		want error
	}{
		{"newer version", []byte("ssv3some newer format"), ErrNewerVersion},
		{"v1 secret", []byte("ssv1\x00\x00\x01\x80data"), ErrInvalidFormat},
		{"no prefix", []byte("not a secret share secret"), ErrInvalidFormat},
		{"too short", []byte("ss"), ErrInvalidFormat},
		{"empty", []byte{}, ErrInvalidFormat},
	}
	for _, tt := range tests {
		if _, err := DecryptV2(privateKey, tt.data); !errors.Is(err, tt.want) {
			t.Errorf("%s: expected %v, got %v", tt.name, tt.want, err)
		}
	}

	// Valid prefix but bad body is a decryption failure
	if _, err := DecryptV2(privateKey, []byte("ssv2garbage")); err == nil {
		t.Error("ssv2 prefix with garbage body should fail")
	}
}

func TestParsePublicKeyV2(t *testing.T) {
	privateKey, _ := GenerateKeyPairV2()
	encoded := EncodePublicKeyV2(privateKey.PublicKey())
	if !strings.HasPrefix(encoded, "ssv2") {
		t.Fatalf("Encoded key should start with 'ssv2', got %q", encoded[:4])
	}

	// Surrounding whitespace is tolerated
	parsed, err := ParsePublicKey("  " + encoded + "\n")
	if err != nil {
		t.Fatalf("Failed to parse key: %v", err)
	}
	if parsed.Version != VersionV2 || parsed.IsLegacy() {
		t.Errorf("Expected a v2 key, got version %q", parsed.Version)
	}
	if !bytes.Equal(parsed.v2.Bytes(), privateKey.PublicKey().Bytes()) {
		t.Error("Parsed key does not match original")
	}
}

func TestParsePublicKeyV1(t *testing.T) {
	_, rsaKey, err := GenerateKeyPairV1()
	if err != nil {
		t.Fatalf("Failed to generate RSA key: %v", err)
	}
	keyBytes, _ := PublicKeyToBytesV1(rsaKey)

	// Exactly what released v1 clients produce
	parsed, err := ParsePublicKey("ssv1" + base64.StdEncoding.EncodeToString(keyBytes))
	if err != nil {
		t.Fatalf("Failed to parse v1 key: %v", err)
	}
	if parsed.Version != VersionV1 || !parsed.IsLegacy() {
		t.Errorf("Expected a legacy v1 key, got version %q", parsed.Version)
	}
	if !parsed.v1.Equal(rsaKey) {
		t.Error("Parsed v1 key does not match original")
	}
}

func TestParsePublicKeyErrors(t *testing.T) {
	privateKey, _ := GenerateKeyPairV2()
	v2Body := base64.StdEncoding.EncodeToString(privateKey.PublicKey().Bytes())

	tests := []struct {
		name  string
		input string
		want  error
	}{
		{"newer version", "ssv3" + v2Body, ErrNewerVersion},
		{"no prefix", v2Body, ErrInvalidFormat},
		{"empty", "", ErrInvalidFormat},
		{"prefix only", "ssv2", ErrInvalidFormat},
		{"bad base64", "ssv2!!!not base64!!!", ErrInvalidFormat},
		{"truncated key", "ssv2" + v2Body[:len(v2Body)/2], ErrInvalidFormat},
		{"v2 body labeled v1", "ssv1" + v2Body, ErrInvalidFormat},
	}
	for _, tt := range tests {
		if _, err := ParsePublicKey(tt.input); !errors.Is(err, tt.want) {
			t.Errorf("%s: expected %v, got %v", tt.name, tt.want, err)
		}
	}
}

// Keys and secrets are pasted into a terminal prompt, which reads at most
// 4096 characters per line (golang.org/x/term). Guard against format growth.
func TestPasteSizes(t *testing.T) {
	privateKey, _ := GenerateKeyPairV2()
	key := FormatPublicKey(EncodePublicKeyV2(privateKey.PublicKey()))

	encrypted, _ := EncryptV2(privateKey.PublicKey(), bytes.Repeat([]byte("x"), 1000))
	secret := FormatSecret([]byte(base64.StdEncoding.EncodeToString(encrypted)))

	const maxPaste = 4096
	if len(key) >= maxPaste {
		t.Errorf("Formatted key is %d chars, must be under %d", len(key), maxPaste)
	}
	if len(secret) >= maxPaste {
		t.Errorf("Formatted secret (1000 byte plaintext) is %d chars, must be under %d", len(secret), maxPaste)
	}
}
