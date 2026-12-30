package interpreter

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"fmt"
)

// NewOAuthState creates an unguessable login state value.
type NewOAuthState struct{}

// Generate returns a random state string.
func (NewOAuthState) Generate() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(b[:]), nil
}

// VerifyOAuthState checks the state returned on the redirect.
type VerifyOAuthState struct{}

// Check compares the expected and returned state values.
func (VerifyOAuthState) Check(want, got string) error {
	if got == "" {
		return fmt.Errorf("missing state on callback")
	}
	if subtle.ConstantTimeCompare([]byte(got), []byte(want)) != 1 {
		return fmt.Errorf("state mismatch: possible CSRF, aborting login")
	}
	return nil
}
