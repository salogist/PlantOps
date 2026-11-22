package auth

import (
	"testing"
)

func TestHashAndComparePassword(t *testing.T) {
	password := "superSecret123!Persian_رمز_عبور"
	hash, err := HashPassword(password)
	if err != nil {
		t.Fatalf("failed to hash password: %v", err)
	}

	match, err := ComparePasswordAndHash(password, hash)
	if err != nil {
		t.Fatalf("failed to compare password: %v", err)
	}
	if !match {
		t.Errorf("expected password to match hash")
	}

	wrongMatch, err := ComparePasswordAndHash("wrongPassword", hash)
	if err != nil {
		t.Fatalf("failed to compare wrong password: %v", err)
	}
	if wrongMatch {
		t.Errorf("expected wrong password not to match")
	}
}

func TestSessionTokenGeneration(t *testing.T) {
	tok1, hash1, err := GenerateSessionToken()
	if err != nil {
		t.Fatalf("failed to generate token: %v", err)
	}
	tok2, hash2, err := GenerateSessionToken()
	if err != nil {
		t.Fatalf("failed to generate token: %v", err)
	}

	if tok1 == tok2 {
		t.Errorf("expected unique tokens")
	}
	if hash1 == hash2 {
		t.Errorf("expected unique hashes")
	}
	if HashSessionToken(tok1) != hash1 {
		t.Errorf("expected hash to be deterministic")
	}
}
