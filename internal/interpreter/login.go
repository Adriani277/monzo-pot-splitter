package interpreter

import (
	"context"
	"fmt"
	"time"

	"github.com/Adriani277/monzo-pot-splitter/internal/service/login"
)

// StartLogin begins the local callback server.
type StartLogin struct {
	Login LoginIO
}

func (s StartLogin) Start(redirectURI string) error {
	return s.Login.Start(redirectURI)
}

// ShowLoginURL prints the auth URL and tries to open a browser.
type ShowLoginURL struct {
	Monzo  MonzoAPI
	Login  LoginIO
	Output Output
}

func (s ShowLoginURL) Show(state string) {
	authURL := s.Monzo.AuthorizationURL(state)
	s.Output.Printf("Open this URL to log in to Monzo:\n%s\n\n", authURL)
	s.Output.Println("Monzo will email you a magic link as part of login. After you finish in the browser, approve access in the Monzo app.")
	s.Login.OpenBrowser(authURL)
}

// AwaitLoginCallback waits for the OAuth redirect.
type AwaitLoginCallback struct {
	Login LoginIO
}

func (a AwaitLoginCallback) Await(ctx context.Context) (login.Callback, error) {
	return a.Login.Wait(ctx, 10*time.Minute)
}

// CloseLogin stops the callback server.
type CloseLogin struct {
	Login LoginIO
}

func (c CloseLogin) Close() error {
	return c.Login.Close()
}

// ExchangeLoginCode swaps the authorization code for tokens.
type ExchangeLoginCode struct {
	Monzo MonzoAPI
}

func (e ExchangeLoginCode) Exchange(ctx context.Context, code string) error {
	if code == "" {
		return fmt.Errorf("missing authorization code")
	}
	_, err := e.Monzo.ExchangeCode(ctx, code)
	return err
}

// WaitForAppApproval polls until Strong Customer Authentication succeeds.
type WaitForAppApproval struct {
	Monzo  MonzoAPI
	Output Output
}

func (w WaitForAppApproval) Wait(ctx context.Context) error {
	w.Output.Println("Tokens saved. Approve access in the Monzo app; waiting until API calls succeed...")
	return w.Monzo.WaitForApproval(ctx, 5*time.Minute, 5*time.Second)
}

// FinishLogin prints the post-login notes.
type FinishLogin struct {
	Output Output
}

func (f FinishLogin) Finish() {
	f.Output.Println("Login complete. You can now run whoami, accounts, balance, pots and transactions.")
	f.Output.Println("Note: full transaction history is only available within 5 minutes of authentication; after that Monzo returns the last 90 days.")
}

// LogoutSession invalidates the remote token.
type LogoutSession struct {
	Monzo  MonzoAPI
	Output Output
}

func (l LogoutSession) Logout(ctx context.Context) {
	if err := l.Monzo.Logout(ctx); err != nil {
		l.Output.Printf("logout request failed (%v); deleting local tokens anyway\n", err)
	}
}

// DeleteStoredTokens removes local tokens.
type DeleteStoredTokens struct {
	Tokens TokenDeleter
	Output Output
}

func (d DeleteStoredTokens) Delete() error {
	if err := d.Tokens.DeleteTokens(); err != nil {
		return err
	}
	d.Output.Println("Logged out.")
	return nil
}
