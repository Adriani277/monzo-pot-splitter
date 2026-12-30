package interpreter

import (
	"context"
	"fmt"
	"time"

	"github.com/Adriani277/monzo-pot-splitter/internal/service/login"
)

// Login runs the OAuth and approval steps against the login and Monzo services.
type Login struct {
	Monzo MonzoAPI
	IO    LoginIO
}

func (l Login) AuthURL(state string) string {
	return l.Monzo.AuthorizationURL(state)
}

func (l Login) Start(redirectURI string) error {
	return l.IO.Start(redirectURI)
}

func (l Login) OpenBrowser(authURL string) {
	l.IO.OpenBrowser(authURL)
}

func (l Login) Wait(ctx context.Context) (login.Callback, error) {
	return l.IO.Wait(ctx, 10*time.Minute)
}

func (l Login) Close() error {
	return l.IO.Close()
}

func (l Login) Exchange(ctx context.Context, code string) error {
	if code == "" {
		return fmt.Errorf("missing authorization code")
	}
	_, err := l.Monzo.ExchangeCode(ctx, code)
	return err
}

func (l Login) WaitForApproval(ctx context.Context) error {
	return l.Monzo.WaitForApproval(ctx, 5*time.Minute, 5*time.Second)
}

// Logout invalidates the remote session and deletes local tokens.
type Logout struct {
	Monzo  MonzoAPI
	Tokens TokenDeleter
}

func (l Logout) Remote(ctx context.Context) error {
	return l.Monzo.Logout(ctx)
}

func (l Logout) Local() error {
	return l.Tokens.DeleteTokens()
}
