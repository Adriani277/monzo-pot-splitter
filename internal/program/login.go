// Package program chains interpreters and handles their errors.
// Programs may use interpreters or other programs. They do not use services.
package program

import (
	"context"
	"fmt"

	"github.com/Adriani277/monzo-pot-splitter/internal/interpreter"
)

// Login chains the OAuth login steps.
type Login struct {
	RedirectURI string
	OAuth       interpreter.NewOAuthState
	Verify      interpreter.VerifyOAuthState
	Flow        interpreter.Login
	Print       interpreter.Printer
}

func (p Login) Run(ctx context.Context) error {
	state, err := p.OAuth.Generate()
	if err != nil {
		return err
	}
	if err := p.Flow.Start(p.RedirectURI); err != nil {
		return err
	}
	defer p.Flow.Close()

	authURL := p.Flow.AuthURL(state)
	p.Print.LoginPrompt(authURL)
	p.Flow.OpenBrowser(authURL)

	cb, err := p.Flow.Wait(ctx)
	if err != nil {
		return err
	}
	if cb.Error != "" {
		return fmt.Errorf("monzo login error: %s", cb.Error)
	}
	if err := p.Verify.Check(state, cb.State); err != nil {
		return err
	}
	if err := p.Flow.Exchange(ctx, cb.Code); err != nil {
		return err
	}
	p.Print.LoginWaiting()
	if err := p.Flow.WaitForApproval(ctx); err != nil {
		return err
	}
	p.Print.LoginDone()
	return nil
}

// Logout chains remote logout and local token deletion.
type Logout struct {
	Flow  interpreter.Logout
	Print interpreter.Printer
}

func (p Logout) Run(ctx context.Context) error {
	if err := p.Flow.Remote(ctx); err != nil {
		p.Print.LogoutFailed(err)
	}
	if err := p.Flow.Local(); err != nil {
		return err
	}
	p.Print.LogoutDone()
	return nil
}
