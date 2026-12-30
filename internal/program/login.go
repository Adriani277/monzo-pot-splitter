// Package program chains interpreters and handles their errors.
// Programs may use interpreters or other programs. They do not use services.
package program

import (
	"context"
	"fmt"

	"github.com/Adriani277/monzo-pot-splitter/internal/interpreter"
)

// Login chains the OAuth login interpreters.
type Login struct {
	RedirectURI string
	NewState    interpreter.NewOAuthState
	Start       interpreter.StartLogin
	ShowURL     interpreter.ShowLoginURL
	Await       interpreter.AwaitLoginCallback
	Close       interpreter.CloseLogin
	Verify      interpreter.VerifyOAuthState
	Exchange    interpreter.ExchangeLoginCode
	Approval    interpreter.WaitForAppApproval
	Finish      interpreter.FinishLogin
}

// Run executes login.
func (p Login) Run(ctx context.Context) error {
	state, err := p.NewState.Generate()
	if err != nil {
		return err
	}
	if err := p.Start.Start(p.RedirectURI); err != nil {
		return err
	}
	defer p.Close.Close()

	p.ShowURL.Show(state)

	cb, err := p.Await.Await(ctx)
	if err != nil {
		return err
	}
	if cb.Error != "" {
		return fmt.Errorf("monzo login error: %s", cb.Error)
	}
	if err := p.Verify.Check(state, cb.State); err != nil {
		return err
	}
	if err := p.Exchange.Exchange(ctx, cb.Code); err != nil {
		return err
	}
	if err := p.Approval.Wait(ctx); err != nil {
		return err
	}
	p.Finish.Finish()
	return nil
}

// Logout chains remote logout and local token deletion.
type Logout struct {
	Remote interpreter.LogoutSession
	Local  interpreter.DeleteStoredTokens
}

// Run executes logout.
func (p Logout) Run(ctx context.Context) error {
	p.Remote.Logout(ctx)
	return p.Local.Delete()
}
