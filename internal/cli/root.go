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
	"github.com/Adriani277/monzo-pot-splitter/internal/service/clock"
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
			if cmd.Name() == "help" || cmd.Name() == "completion" {
				return nil
			}
			return rt.init()
		},
		PersistentPostRun: func(cmd *cobra.Command, args []string) {
			rt.close()
		},
	}
	root.PersistentFlags().BoolVar(&rt.jsonOut, "json", false, "print raw JSON instead of tables")

	root.AddCommand(
		rt.loginCmd(),
		rt.logoutCmd(),
		rt.whoamiCmd(),
		rt.accountsCmd(),
		rt.balanceCmd(),
		rt.potsCmd(),
		rt.transactionsCmd(),
	)
	return root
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

	out := &output.CLI{Out: os.Stdout, AsJSON: rt.jsonOut}
	loginIO := &login.Service{}
	clk := clock.SystemClock{}

	rt.login = program.Login{
		RedirectURI: cfg.RedirectURI,
		Start:       interpreter.StartLogin{Login: loginIO},
		ShowURL:     interpreter.ShowLoginURL{Monzo: monzoAPI, Login: loginIO, Output: out},
		Await:       interpreter.AwaitLoginCallback{Login: loginIO},
		Close:       interpreter.CloseLogin{Login: loginIO},
		Exchange:    interpreter.ExchangeLoginCode{Monzo: monzoAPI},
		Approval:    interpreter.WaitForAppApproval{Monzo: monzoAPI, Output: out},
		Finish:      interpreter.FinishLogin{Output: out},
	}
	rt.logout = program.Logout{
		Remote: interpreter.LogoutSession{Monzo: monzoAPI, Output: out},
		Local:  interpreter.DeleteStoredTokens{Tokens: st, Output: out},
	}
	rt.whoami = program.WhoAmI{
		Read:  interpreter.ReadWhoAmI{Monzo: monzoAPI},
		Print: interpreter.PrintWhoAmI{Output: out},
	}
	rt.accounts = program.Accounts{
		Read:  interpreter.ReadAccounts{Monzo: monzoAPI},
		Print: interpreter.PrintAccounts{Output: out},
	}
	rt.balance = program.Balance{
		Account: interpreter.SelectMainAccount{Monzo: monzoAPI},
		Read:    interpreter.ReadBalance{Monzo: monzoAPI},
		Print:   interpreter.PrintBalance{Output: out},
	}
	rt.pots = program.Pots{
		Account: interpreter.SelectMainAccount{Monzo: monzoAPI},
		Read:    interpreter.ReadPots{Monzo: monzoAPI},
		Print:   interpreter.PrintPots{Output: out},
	}
	rt.txs = program.Transactions{
		Since:   interpreter.ParseSince{Clock: clk},
		Account: interpreter.SelectMainAccount{Monzo: monzoAPI},
		Read:    interpreter.ReadTransactions{Monzo: monzoAPI},
		Print:   interpreter.PrintTransactions{Output: out},
	}
	return nil
}

func (rt *runtime) close() {
	if rt.store != nil {
		_ = rt.store.Close()
		rt.store = nil
	}
}

func (rt *runtime) loginCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "login",
		Short: "Authenticate with Monzo and wait for in-app approval",
		RunE: func(cmd *cobra.Command, args []string) error {
			return rt.login.Run(cmd.Context())
		},
	}
}

func (rt *runtime) logoutCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "logout",
		Short: "Invalidate the access token and delete stored tokens",
		RunE: func(cmd *cobra.Command, args []string) error {
			return rt.logout.Run(cmd.Context())
		},
	}
}

func (rt *runtime) whoamiCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "whoami",
		Short: "Show the authenticated user",
		RunE: func(cmd *cobra.Command, args []string) error {
			return rt.whoami.Run(cmd.Context())
		},
	}
}

func (rt *runtime) accountsCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "accounts",
		Short: "List accounts",
		RunE: func(cmd *cobra.Command, args []string) error {
			return rt.accounts.Run(cmd.Context())
		},
	}
}

func (rt *runtime) balanceCmd() *cobra.Command {
	var accountID string
	cmd := &cobra.Command{
		Use:   "balance",
		Short: "Show Main Account balance",
		RunE: func(cmd *cobra.Command, args []string) error {
			return rt.balance.Run(cmd.Context(), accountID)
		},
	}
	cmd.Flags().StringVar(&accountID, "account", "", "Main Account id; required when several uk_retail accounts are open")
	return cmd
}

func (rt *runtime) potsCmd() *cobra.Command {
	var accountID string
	cmd := &cobra.Command{
		Use:   "pots",
		Short: "List pots on the Main Account",
		RunE: func(cmd *cobra.Command, args []string) error {
			return rt.pots.Run(cmd.Context(), accountID)
		},
	}
	cmd.Flags().StringVar(&accountID, "account", "", "Main Account id; required when several uk_retail accounts are open")
	return cmd
}

func (rt *runtime) transactionsCmd() *cobra.Command {
	var accountID, since string
	var limit int
	cmd := &cobra.Command{
		Use:   "transactions",
		Short: "List transactions, marking incoming payments",
		RunE: func(cmd *cobra.Command, args []string) error {
			if limit < 0 {
				return fmt.Errorf("--limit must be a positive integer")
			}
			return rt.txs.Run(cmd.Context(), accountID, since, limit)
		},
	}
	cmd.Flags().StringVar(&accountID, "account", "", "Main Account id; required when several uk_retail accounts are open")
	cmd.Flags().StringVar(&since, "since", "", "start of the window as 3d, 24h or RFC3339")
	cmd.Flags().IntVar(&limit, "limit", 0, "maximum number of transactions to return")
	return cmd
}
