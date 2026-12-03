package core

import (
	"crypto/hpke"
	"crypto/rsa"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
)

// Format versions. A version prefix starts every key (as text, before the
// base64) and every encrypted secret (as bytes, inside the base64), so
// clients can tell a newer format apart from bad input.
const (
	// VersionV1 is RSA-3072 OAEP + AES-256-GCM. Legacy: see crypto_v1.go.
	VersionV1 = "ssv1"
	// VersionV2 is HPKE (RFC 9180) with the hybrid post-quantum KEM
	// ML-KEM-1024 + P-384, HKDF-SHA384 and AES-256-GCM.
	VersionV2 = "ssv2"

	versionPrefixLen = 4
)

// ErrNewerVersion means the input was made by a newer SecretShare release.
var ErrNewerVersion = errors.New("made by a newer version of SecretShare - please upgrade")

// ErrInvalidFormat means the input is not a SecretShare key or secret.
var ErrInvalidFormat = errors.New("invalid format")

// hpkeInfo binds every v2 ciphertext to this application and format version.
var hpkeInfo = []byte("SecretShare " + VersionV2)

var (
	v2KEM  = hpke.MLKEM1024P384()
	v2KDF  = hpke.HKDFSHA384()
	v2AEAD = hpke.AES256GCM()
)

// GenerateKeyPairV2 generates a new v2 (ML-KEM-1024 + P-384) key pair.
func GenerateKeyPairV2() (hpke.PrivateKey, error) {
	privateKey, err := v2KEM.GenerateKey()
	if err != nil {
		return nil, fmt.Errorf("failed to generate key pair: %w", err)
	}
	return privateKey, nil
}

// EncryptV2 encrypts data to a v2 public key with HPKE.
// Format: [ssv2][HPKE encapsulated key + AES-256-GCM ciphertext]
func EncryptV2(publicKey hpke.PublicKey, data []byte) ([]byte, error) {
	sealed, err := hpke.Seal(publicKey, v2KDF, v2AEAD, hpkeInfo, data)
	if err != nil {
		return nil, fmt.Errorf("failed to encrypt: %w", err)
	}
	return append([]byte(VersionV2), sealed...), nil
}

// DecryptV2 decrypts data produced by EncryptV2.
func DecryptV2(privateKey hpke.PrivateKey, encryptedData []byte) ([]byte, error) {
	if len(encryptedData) < versionPrefixLen {
		return nil, ErrInvalidFormat
	}
	switch version := string(encryptedData[:versionPrefixLen]); {
	case version == VersionV2:
		// Supported
	case version == VersionV1:
		// A v1 secret can only be encrypted to a v1 key, which this release never issues.
		return nil, ErrInvalidFormat
	case strings.HasPrefix(version, "ssv"):
		return nil, ErrNewerVersion
	default:
		return nil, ErrInvalidFormat
	}

	plaintext, err := hpke.Open(privateKey, v2KDF, v2AEAD, hpkeInfo, encryptedData[versionPrefixLen:])
	if err != nil {
		return nil, fmt.Errorf("failed to decrypt data: %w", err)
	}
	return plaintext, nil
}

// PublicKey is a receiver's public key: v2, or legacy v1 from an older receiver.
type PublicKey struct {
	Version string
	v1      *rsa.PublicKey
	v2      hpke.PublicKey
}

// IsLegacy reports whether the key is the older RSA-3072 (v1) format.
func (pk *PublicKey) IsLegacy() bool {
	return pk.Version == VersionV1
}

// EncodePublicKeyV2 encodes a v2 public key for sharing: "ssv2" + base64.
func EncodePublicKeyV2(publicKey hpke.PublicKey) string {
	return VersionV2 + base64.StdEncoding.EncodeToString(publicKey.Bytes())
}

// ParsePublicKey parses a shared public key ("ssv1" or "ssv2" + base64).
// Returns ErrNewerVersion for a key from a newer release.
func ParsePublicKey(encoded string) (*PublicKey, error) {
	encoded = strings.TrimSpace(encoded)
	if len(encoded) < versionPrefixLen || !strings.HasPrefix(encoded, "ssv") {
		return nil, ErrInvalidFormat
	}
	version := encoded[:versionPrefixLen]
	if version != VersionV1 && version != VersionV2 {
		return nil, ErrNewerVersion
	}

	keyBytes, err := base64.StdEncoding.DecodeString(encoded[versionPrefixLen:])
	if err != nil {
		return nil, ErrInvalidFormat
	}

	if version == VersionV1 {
		rsaKey, err := BytesToPublicKeyV1(keyBytes)
		if err != nil {
			return nil, ErrInvalidFormat
		}
		return &PublicKey{Version: VersionV1, v1: rsaKey}, nil
	}

	hpkeKey, err := v2KEM.NewPublicKey(keyBytes)
	if err != nil {
		return nil, ErrInvalidFormat
	}
	return &PublicKey{Version: VersionV2, v2: hpkeKey}, nil
}
