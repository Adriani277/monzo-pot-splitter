package interpreter

import (
	"github.com/Adriani277/monzo-pot-splitter/internal/service/monzo"
)

// Printer writes command results.
type Printer struct {
	Out Output
}

func (p Printer) WhoAmI(v monzo.WhoAmI) error { return p.Out.WhoAmI(v) }

func (p Printer) Accounts(v []monzo.Account) error { return p.Out.Accounts(v) }

func (p Printer) Balance(accountID string, v monzo.Balance) error {
	return p.Out.Balance(accountID, v)
}

func (p Printer) Pots(v []monzo.Pot) error { return p.Out.Pots(v) }

func (p Printer) Transactions(v []monzo.Transaction) error { return p.Out.Transactions(v) }

func (p Printer) LoginPrompt(authURL string) {
	p.Out.Printf("Open this URL to log in to Monzo:\n%s\n\n", authURL)
	p.Out.Println("Monzo will email you a magic link as part of login. After you finish in the browser, approve access in the Monzo app.")
}

func (p Printer) LoginWaiting() {
	p.Out.Println("Tokens saved. Approve access in the Monzo app; waiting until API calls succeed...")
}

func (p Printer) LoginDone() {
	p.Out.Println("Login complete. You can now run whoami, accounts, balance, pots and transactions.")
	p.Out.Println("Note: full transaction history is only available within 5 minutes of authentication; after that Monzo returns the last 90 days.")
}

func (p Printer) LogoutFailed(err error) {
	p.Out.Printf("logout request failed (%v); deleting local tokens anyway\n", err)
}

func (p Printer) LogoutDone() {
	p.Out.Println("Logged out.")
}
