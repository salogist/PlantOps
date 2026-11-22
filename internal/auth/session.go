package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
)

// GenerateSessionToken creates a cryptographically secure 256-bit random opaque token.
func GenerateSessionToken() (token string, tokenHash string, err error) {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", "", fmt.Errorf("generating random session bytes: %w", err)
	}

	token = hex.EncodeToString(bytes)
	tokenHash = HashSessionToken(token)
	return token, tokenHash, nil
}

// HashSessionToken hashes an opaque token using SHA-256 for secure server-side storage.
func HashSessionToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
