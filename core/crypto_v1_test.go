package core

import (
	"testing"
)

func TestGenerateKeyPairV1(t *testing.T) {
	privateKey, publicKey, err := GenerateKeyPairV1()
	if err != nil {
		t.Fatalf("Failed to generate key pair: %v", err)
	}

	if privateKey == nil {
		t.Error("Private key should not be nil")
	}

	if publicKey == nil {
		t.Error("Public key should not be nil")
	}

	if privateKey.PublicKey.N.Cmp(publicKey.N) != 0 {
		t.Error("Generated private and public keys do not match")
	}

	if privateKey.PublicKey.E != publicKey.E {
		t.Error("Generated private and public keys do not match")
	}
}

func TestGenerateSymmetricKey(t *testing.T) {
	key, err := GenerateSymmetricKey()
	if err != nil {
		t.Fatalf("Failed to generate symmetric key: %v", err)
	}

	if len(key) != 32 {
		t.Errorf("Expected key length of 32 bytes, got %d", len(key))
	}
}

func TestGenerateNonce(t *testing.T) {
	nonce, err := GenerateNonce()
	if err != nil {
		t.Fatalf("Failed to generate nonce: %v", err)
	}

	if len(nonce) != 12 {
		t.Errorf("Expected nonce length of 12 bytes, got %d", len(nonce))
	}
}

func TestHybridEncryptDecrypt(t *testing.T) {
	// Generate key pair
	privateKey, publicKey, err := GenerateKeyPairV1()
	if err != nil {
		t.Fatalf("Failed to generate key pair: %v", err)
	}

	// Test data
	testData := []byte("This is a secret message for testing hybrid encryption")

	// Encrypt
	encryptedData, err := HybridEncryptV1(publicKey, testData)
	if err != nil {
		t.Fatalf("Failed to encrypt data: %v", err)
	}

	if len(encryptedData) == 0 {
		t.Error("Encrypted data should not be empty")
	}

	// Check that the encrypted data starts with "ssv1"
	if len(encryptedData) < 4 || string(encryptedData[0:4]) != "ssv1" {
		t.Error("Encrypted data should start with 'ssv1' format version")
	}

	// Decrypt
	decryptedData, err := HybridDecryptV1(privateKey, encryptedData)
	if err != nil {
		t.Fatalf("Failed to decrypt data: %v", err)
	}

	// Compare
	if string(testData) != string(decryptedData) {
		t.Errorf("Decrypted data does not match original. Expected: %s, Got: %s",
			string(testData), string(decryptedData))
	}
}

func TestPublicKeyToBytesAndBack(t *testing.T) {
	// Generate key pair
	_, publicKey, err := GenerateKeyPairV1()
	if err != nil {
		t.Fatalf("Failed to generate key pair: %v", err)
	}

	// Convert to bytes
	publicKeyBytes, err := PublicKeyToBytesV1(publicKey)
	if err != nil {
		t.Fatalf("Failed to convert public key to bytes: %v", err)
	}

	if len(publicKeyBytes) == 0 {
		t.Error("Public key bytes should not be empty")
	}

	// Convert back to public key
	reconstructedPublicKey, err := BytesToPublicKeyV1(publicKeyBytes)
	if err != nil {
		t.Fatalf("Failed to convert bytes to public key: %v", err)
	}

	if reconstructedPublicKey == nil {
		t.Error("Reconstructed public key should not be nil")
	}

	// Compare
	if publicKey.N.Cmp(reconstructedPublicKey.N) != 0 {
		t.Error("Original and reconstructed public keys do not match")
	}

	if publicKey.E != reconstructedPublicKey.E {
		t.Error("Original and reconstructed public keys do not match")
	}
}

func TestHybridDecryptValidFormat(t *testing.T) {
	// Generate key pair
	privateKey, publicKey, err := GenerateKeyPairV1()
	if err != nil {
		t.Fatalf("Failed to generate key pair: %v", err)
	}

	// Test data
	testData := []byte("This is a secret message for testing hybrid encryption")

	// Encrypt data (which will add "ssv1" prefix)
	encryptedData, err := HybridEncryptV1(publicKey, testData)
	if err != nil {
		t.Fatalf("Failed to encrypt data: %v", err)
	}

	// Decrypt data
	decryptedData, err := HybridDecryptV1(privateKey, encryptedData)
	if err != nil {
		t.Fatalf("Failed to decrypt data with valid format: %v", err)
	}

	// Compare
	if string(testData) != string(decryptedData) {
		t.Errorf("Decrypted data does not match original. Expected: %s, Got: %s",
			string(testData), string(decryptedData))
	}
}

func TestHybridDecryptNewerVersion(t *testing.T) {
	// Generate key pair
	privateKey, _, err := GenerateKeyPairV1()
	if err != nil {
		t.Fatalf("Failed to generate key pair: %v", err)
	}

	// Create test data with "ssv" prefix but not "ssv1"
	testData := []byte("ssv2some data that would normally be encrypted")

	// Try to decrypt
	_, err = HybridDecryptV1(privateKey, testData)
	if err == nil {
		t.Error("Expected error when decrypting data with newer version")
	}

	// Check error message
	expectedMsg := "this secret was sent using a newer version of SecretShare - please upgrade"
	if err.Error() != expectedMsg {
		t.Errorf("Expected error message '%s', got '%s'", expectedMsg, err.Error())
	}
}

func TestHybridDecryptInvalidFormat(t *testing.T) {
	// Generate key pair
	privateKey, _, err := GenerateKeyPairV1()
	if err != nil {
		t.Fatalf("Failed to generate key pair: %v", err)
	}

	// Create test data with invalid format
	testData := []byte("invalid format data")

	// Try to decrypt
	_, err = HybridDecryptV1(privateKey, testData)
	if err == nil {
		t.Error("Expected error when decrypting data with invalid format")
	}

	// Check error message
	expectedMsg := "invalid encrypted data format"
	if err.Error() != expectedMsg {
		t.Errorf("Expected error message '%s', got '%s'", expectedMsg, err.Error())
	}
}
