package store

import (
	"errors"
	"fmt"

	"github.com/Adriani277/monzo-pot-splitter/internal/service/monzo"
)

// TokenAdapter exposes SQLite tokens as the Monzo token-store trait.
type TokenAdapter struct {
	Store *Store
}

// LoadTokens returns the stored pair.
func (a TokenAdapter) LoadTokens() (monzo.Tokens, error) {
	t, err := a.Store.LoadTokens()
	if err != nil {
		if errors.Is(err, ErrNoTokens) {
			return monzo.Tokens{}, fmt.Errorf("not logged in; run monzo-pot-splitter login")
		}
		return monzo.Tokens{}, err
	}
	return monzo.Tokens{
		AccessToken:  t.AccessToken,
		RefreshToken: t.RefreshToken,
		Expiry:       t.Expiry,
		UserID:       t.UserID,
		ClientID:     t.ClientID,
	}, nil
}

// SaveTokens persists the pair.
func (a TokenAdapter) SaveTokens(t monzo.Tokens) error {
	return a.Store.SaveTokens(Tokens{
		AccessToken:  t.AccessToken,
		RefreshToken: t.RefreshToken,
		Expiry:       t.Expiry,
		UserID:       t.UserID,
		ClientID:     t.ClientID,
	})
}
