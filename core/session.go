package core

import (
	"crypto/hpke"
	"fmt"
)

// ReceiverSession represents a session where the user is receiving a secret.
// Receivers always use the current (v2) format.
type ReceiverSession struct {
	privateKey hpke.PrivateKey
}

// SenderSession represents a session where the user is sending a secret
type SenderSession struct {
	receiverPublicKey *PublicKey
}

// NewReceiverSession creates a new receiver session with a fresh key pair
func NewReceiverSession() (*ReceiverSession, error) {
	privateKey, err := GenerateKeyPairV2()
	if err != nil {
		return nil, fmt.Errorf("failed to generate key pair: %w", err)
	}

	return &ReceiverSession{
		privateKey: privateKey,
	}, nil
}

// NewSenderSession creates a new sender session with the receiver's public key
func NewSenderSession(receiverPublicKey *PublicKey) *SenderSession {
	return &SenderSession{
		receiverPublicKey: receiverPublicKey,
	}
}

// EncodedPublicKey returns the receiver's public key encoded for sharing
func (rs *ReceiverSession) EncodedPublicKey() string {
	return EncodePublicKeyV2(rs.privateKey.PublicKey())
}

// EncryptSecret encrypts a secret to the receiver's public key, in the
// receiver's format version so an older receiver can decrypt it.
func (ss *SenderSession) EncryptSecret(secret []byte) ([]byte, error) {
	if ss.receiverPublicKey == nil {
		return nil, fmt.Errorf("receiver public key is not set")
	}

	var encryptedData []byte
	var err error
	switch ss.receiverPublicKey.Version {
	case VersionV1:
		encryptedData, err = HybridEncryptV1(ss.receiverPublicKey.v1, secret)
	case VersionV2:
		encryptedData, err = EncryptV2(ss.receiverPublicKey.v2, secret)
	default:
		err = fmt.Errorf("unsupported key version %q", ss.receiverPublicKey.Version)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to encrypt secret: %w", err)
	}

	return encryptedData, nil
}

// DecryptSecret decrypts a secret using the receiver's private key
func (rs *ReceiverSession) DecryptSecret(encryptedSecret []byte) ([]byte, error) {
	if rs.privateKey == nil {
		return nil, fmt.Errorf("private key is not set")
	}

	decryptedData, err := DecryptV2(rs.privateKey, encryptedSecret)
	if err != nil {
		return nil, fmt.Errorf("failed to decrypt secret: %w", err)
	}

	return decryptedData, nil
}
