package core

import (
	"fmt"
)

// FormatPublicKey formats an encoded public key (see EncodePublicKeyV2, which
// adds the version prefix) with XML-like tags for sharing
func FormatPublicKey(key string) string {
	return fmt.Sprintf("<secret_share_key>%s</secret_share_key>", key)
}

// FormatSecret formats an encrypted secret with XML-like tags for sharing
func FormatSecret(secret []byte) string {
	return fmt.Sprintf("<secret_share_secret>%s</secret_share_secret>", string(secret))
}
