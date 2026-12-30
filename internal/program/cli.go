package program

import (
	"context"
	"fmt"
)

const usage = `monzo-pot-splitter is a read-only Monzo CLI.

Usage:
  monzo-pot-splitter [--json] <command> [flags]

Commands:
  login                         Authenticate with Monzo and wait for in-app approval
  logout                        Invalidate the access token and delete stored tokens
  whoami                        Show the authenticated user
  accounts                      List accounts
  balance [--account ID]        Show Main Account balance
  pots [--account ID]           List pots on the Main Account
  transactions [--account ID] [--since 3d|RFC3339] [--limit N]
                                List transactions, marking incoming payments

Environment:
  MONZO_CLIENT_ID, MONZO_CLIENT_SECRET, MONZO_REDIRECT_URI, MPS_DATA_DIR
`

// CLI chains the command programs.
type CLI struct {
	Login        Login
	Logout       Logout
	WhoAmI       WhoAmI
	Accounts     Accounts
	Balance      Balance
	Pots         Pots
	Transactions Transactions
	Help         func()
}

// Run dispatches a CLI command. args should exclude the program name.
func (p CLI) Run(ctx context.Context, args []string) error {
	filtered := make([]string, 0, len(args))
	for _, a := range args {
		if a == "--json" {
			continue
		}
		filtered = append(filtered, a)
	}
	if len(filtered) == 0 || filtered[0] == "help" || filtered[0] == "-h" || filtered[0] == "--help" {
		if p.Help != nil {
			p.Help()
		}
		return nil
	}

	cmd := filtered[0]
	cmdArgs := filtered[1:]
	switch cmd {
	case "login":
		return p.Login.Run(ctx)
	case "logout":
		return p.Logout.Run(ctx)
	case "whoami":
		return p.WhoAmI.Run(ctx)
	case "accounts":
		return p.Accounts.Run(ctx)
	case "balance":
		return p.Balance.Run(ctx, cmdArgs)
	case "pots":
		return p.Pots.Run(ctx, cmdArgs)
	case "transactions":
		return p.Transactions.Run(ctx, cmdArgs)
	default:
		return fmt.Errorf("unknown command %q\n\n%s", cmd, usage)
	}
}

// Usage is the CLI help text.
func Usage() string {
	return usage
}
