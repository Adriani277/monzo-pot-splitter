// Package cli is the Cobra command tree. It parses flags and then runs programs.
package cli

import (
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/spf13/cobra"

	"github.com/Adriani277/monzo-pot-splitter/internal/interpreter"
	"github.com/Adriani277/monzo-pot-splitter/internal/program"
	"github.com/Adriani277/monzo-pot-splitter/internal/service/config"
	"github.com/Adriani277/monzo-pot-splitter/internal/service/login"
	"github.com/Adriani277/monzo-pot-splitter/internal/service/monzo"
	"github.com/Adriani277/monzo-pot-splitter/internal/service/output"
	"github.com/Adriani277/monzo-pot-splitter/internal/service/store"
)

type runtime struct {
	jsonOut  bool
	store    *store.Store
	login    program.Login
	logout   program.Logout
	whoami   program.WhoAmI
	accounts program.Accounts
	balance  program.Balance
	pots     program.Pots
	txs      program.Transactions
}

// NewRoot builds the Cobra root command.
func NewRoot() *cobra.Command {
	rt := &runtime{}
	root := &cobra.Command{
		Use:           "monzo-pot-splitter",
		Short:         "Read-only Monzo CLI for the pot splitter",
		SilenceUsage:  true,
		SilenceErrors: true,
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			if cmd.Name() == "help" {
				return nil
			}
			return rt.init()
		},
		PersistentPostRun: func(cmd *cobra.Command, args []string) {
			rt.close()
		},
	}
	root.CompletionOptions.DisableDefaultCmd = true
	root.PersistentFlags().BoolVar(&rt.jsonOut, "json", false, "print raw JSON instead of tables")

	root.AddCommand(loginCmd(rt), logoutCmd(rt), whoamiCmd(rt), accountsCmd(rt), balanceCmd(rt), potsCmd(rt), transactionsCmd(rt))
	return root
}

func loginCmd(rt *runtime) *cobra.Command {
	return &cobra.Command{
		Use:   "login",
		Short: "Authenticate with Monzo and wait for in-app approval",
		RunE:  func(cmd *cobra.Command, args []string) error { return rt.login.Run(cmd.Context()) },
	}
}

func logoutCmd(rt *runtime) *cobra.Command {
	return &cobra.Command{
		Use:   "logout",
		Short: "Invalidate the access token and delete stored tokens",
		RunE:  func(cmd *cobra.Command, args []string) error { return rt.logout.Run(cmd.Context()) },
	}
}

func whoamiCmd(rt *runtime) *cobra.Command {
	return &cobra.Command{
		Use:   "whoami",
		Short: "Show the authenticated user",
		RunE:  func(cmd *cobra.Command, args []string) error { return rt.whoami.Run(cmd.Context()) },
	}
}

func accountsCmd(rt *runtime) *cobra.Command {
	return &cobra.Command{
		Use:   "accounts",
		Short: "List accounts",
		RunE:  func(cmd *cobra.Command, args []string) error { return rt.accounts.Run(cmd.Context()) },
	}
}

func balanceCmd(rt *runtime) *cobra.Command {
	var accountID string
	cmd := &cobra.Command{
		Use:   "balance",
		Short: "Show Main Account balance",
		RunE:  func(cmd *cobra.Command, args []string) error { return rt.balance.Run(cmd.Context(), accountID) },
	}
	cmd.Flags().StringVar(&accountID, "account", "", "Main Account id")
	return cmd
}

func potsCmd(rt *runtime) *cobra.Command {
	var accountID string
	cmd := &cobra.Command{
		Use:   "pots",
		Short: "List pots on the Main Account",
		RunE:  func(cmd *cobra.Command, args []string) error { return rt.pots.Run(cmd.Context(), accountID) },
	}
	cmd.Flags().StringVar(&accountID, "account", "", "Main Account id")
	return cmd
}

func transactionsCmd(rt *runtime) *cobra.Command {
	var accountID, since string
	var limit int
	cmd := &cobra.Command{
		Use:   "transactions",
		Short: "List transactions, marking incoming payments",
		RunE: func(cmd *cobra.Command, args []string) error {
			if limit < 0 {
				return fmt.Errorf("--limit must be >= 0")
			}
			return rt.txs.Run(cmd.Context(), accountID, since, limit)
		},
	}
	cmd.Flags().StringVar(&accountID, "account", "", "Main Account id")
	cmd.Flags().StringVar(&since, "since", "", "3d, 24h or RFC3339")
	cmd.Flags().IntVar(&limit, "limit", 0, "maximum transactions to return")
	return cmd
}

func (rt *runtime) init() error {
	if rt.store != nil {
		return nil
	}
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	if err := config.EnsureDataDir(cfg.DataDir); err != nil {
		return err
	}
	st, err := store.Open(config.DBPath(cfg.DataDir))
	if err != nil {
		return err
	}
	rt.store = st

	monzoAPI := monzo.New(&http.Client{Timeout: 30 * time.Second}, store.TokenAdapter{Store: st}, monzo.NewLimiter(cfg.RatePerSecond, cfg.RateBurst))
	monzoAPI.ClientID = cfg.ClientID
	monzoAPI.ClientSecret = cfg.ClientSecret
	monzoAPI.RedirectURI = cfg.RedirectURI

	reader := interpreter.Reader{Monzo: monzoAPI}
	printer := interpreter.Printer{Out: &output.CLI{Out: os.Stdout, AsJSON: rt.jsonOut}}

	rt.login = program.Login{
		RedirectURI: cfg.RedirectURI,
		Flow:        interpreter.Login{Monzo: monzoAPI, IO: &login.Service{}},
		Print:       printer,
	}
	rt.logout = program.Logout{
		Flow:  interpreter.Logout{Monzo: monzoAPI, Tokens: st},
		Print: printer,
	}
	rt.whoami = program.WhoAmI{Read: reader, Print: printer}
	rt.accounts = program.Accounts{Read: reader, Print: printer}
	rt.balance = program.Balance{Read: reader, Print: printer}
	rt.pots = program.Pots{Read: reader, Print: printer}
	rt.txs = program.Transactions{Read: reader, Print: printer}
	return nil
}

func (rt *runtime) close() {
	if rt.store != nil {
		_ = rt.store.Close()
		rt.store = nil
	}
}
