package core

import (
	"bytes"
	"encoding/base64"
	"errors"
	"testing"
)

func TestReceiverSenderSession(t *testing.T) {
	receiver, err := NewReceiverSession()
	if err != nil {
		t.Fatalf("Failed to create receiver session: %v", err)
	}

	publicKey, err := ParsePublicKey(receiver.EncodedPublicKey())
	if err != nil {
		t.Fatalf("Failed to parse receiver's key: %v", err)
	}
	if publicKey.IsLegacy() {
		t.Error("New receivers should issue v2 keys")
	}

	secret := []byte("This is a test secret")
	encrypted, err := NewSenderSession(publicKey).EncryptSecret(secret)
	if err != nil {
		t.Fatalf("Failed to encrypt secret: %v", err)
	}
	if !bytes.HasPrefix(encrypted, []byte("ssv2")) {
		t.Errorf("Expected a v2 secret, got prefix %q", encrypted[:4])
	}

	decrypted, err := receiver.DecryptSecret(encrypted)
	if err != nil {
		t.Fatalf("Failed to decrypt secret: %v", err)
	}
	if !bytes.Equal(decrypted, secret) {
		t.Errorf("Decrypted secret does not match original")
	}
}

// A current sender replying to an older (v1) receiver must produce a secret
// the older release can decrypt.
func TestSenderSessionLegacyReceiver(t *testing.T) {
	rsaPrivate, rsaPublic, err := GenerateKeyPairV1()
	if err != nil {
		t.Fatalf("Failed to generate RSA key: %v", err)
	}
	keyBytes, _ := PublicKeyToBytesV1(rsaPublic)
	publicKey, err := ParsePublicKey("ssv1" + base64.StdEncoding.EncodeToString(keyBytes))
	if err != nil {
		t.Fatalf("Failed to parse v1 key: %v", err)
	}

	secret := []byte("for an old receiver")
	encrypted, err := NewSenderSession(publicKey).EncryptSecret(secret)
	if err != nil {
		t.Fatalf("Failed to encrypt secret: %v", err)
	}
	if !bytes.HasPrefix(encrypted, []byte("ssv1")) {
		t.Errorf("Expected a v1 secret, got prefix %q", encrypted[:4])
	}

	// HybridDecryptV1 is the decryption code shipped in v1 releases
	decrypted, err := HybridDecryptV1(rsaPrivate, encrypted)
	if err != nil {
		t.Fatalf("v1 receiver failed to decrypt: %v", err)
	}
	if !bytes.Equal(decrypted, secret) {
		t.Errorf("Decrypted secret does not match original")
	}
}

func TestReceiverSessionNewerVersionSecret(t *testing.T) {
	receiver, _ := NewReceiverSession()
	_, err := receiver.DecryptSecret([]byte("ssv3from the future"))
	if !errors.Is(err, ErrNewerVersion) {
		t.Errorf("Expected ErrNewerVersion, got %v", err)
	}
}

func TestSenderSessionWithNilPublicKey(t *testing.T) {
	if _, err := NewSenderSession(nil).EncryptSecret([]byte("test")); err == nil {
		t.Error("Expected error when encrypting with nil public key")
	}
}

func TestReceiverSessionWithNilPrivateKey(t *testing.T) {
	receiver := &ReceiverSession{privateKey: nil}
	if _, err := receiver.DecryptSecret([]byte("test")); err == nil {
		t.Error("Expected error when decrypting with nil private key")
	}
}
