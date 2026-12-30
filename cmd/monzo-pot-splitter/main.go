package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/Adriani277/monzo-pot-splitter/internal/interpreter"
	"github.com/Adriani277/monzo-pot-splitter/internal/program"
	"github.com/Adriani277/monzo-pot-splitter/internal/service/clock"
	"github.com/Adriani277/monzo-pot-splitter/internal/service/config"
	"github.com/Adriani277/monzo-pot-splitter/internal/service/login"
	"github.com/Adriani277/monzo-pot-splitter/internal/service/monzo"
	"github.com/Adriani277/monzo-pot-splitter/internal/service/output"
	"github.com/Adriani277/monzo-pot-splitter/internal/service/store"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	jsonOut := false
	for _, a := range args {
		if a == "--json" {
			jsonOut = true
			break
		}
	}
	if len(args) == 0 || args[0] == "help" || args[0] == "-h" || args[0] == "--help" {
		fmt.Fprint(os.Stdout, program.Usage())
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
	defer st.Close()

	monzoAPI := monzo.New(&http.Client{Timeout: 30 * time.Second}, store.TokenAdapter{Store: st}, monzo.NewLimiter(cfg.RatePerSecond, cfg.RateBurst))
	monzoAPI.ClientID = cfg.ClientID
	monzoAPI.ClientSecret = cfg.ClientSecret
	monzoAPI.RedirectURI = cfg.RedirectURI

	out := &output.CLI{Out: os.Stdout, AsJSON: jsonOut}
	loginIO := &login.Service{}
	clk := clock.SystemClock{}

	cli := program.CLI{
		Login: program.Login{
			RedirectURI: cfg.RedirectURI,
			Start:       interpreter.StartLogin{Login: loginIO},
			ShowURL:     interpreter.ShowLoginURL{Monzo: monzoAPI, Login: loginIO, Output: out},
			Await:       interpreter.AwaitLoginCallback{Login: loginIO},
			Close:       interpreter.CloseLogin{Login: loginIO},
			Exchange:    interpreter.ExchangeLoginCode{Monzo: monzoAPI},
			Approval:    interpreter.WaitForAppApproval{Monzo: monzoAPI, Output: out},
			Finish:      interpreter.FinishLogin{Output: out},
		},
		Logout: program.Logout{
			Remote: interpreter.LogoutSession{Monzo: monzoAPI, Output: out},
			Local:  interpreter.DeleteStoredTokens{Tokens: st, Output: out},
		},
		WhoAmI: program.WhoAmI{
			Read:  interpreter.ReadWhoAmI{Monzo: monzoAPI},
			Print: interpreter.PrintWhoAmI{Output: out},
		},
		Accounts: program.Accounts{
			Read:  interpreter.ReadAccounts{Monzo: monzoAPI},
			Print: interpreter.PrintAccounts{Output: out},
		},
		Balance: program.Balance{
			Account: interpreter.SelectMainAccount{Monzo: monzoAPI},
			Read:    interpreter.ReadBalance{Monzo: monzoAPI},
			Print:   interpreter.PrintBalance{Output: out},
		},
		Pots: program.Pots{
			Account: interpreter.SelectMainAccount{Monzo: monzoAPI},
			Read:    interpreter.ReadPots{Monzo: monzoAPI},
			Print:   interpreter.PrintPots{Output: out},
		},
		Transactions: program.Transactions{
			Since:   interpreter.ParseSince{Clock: clk},
			Account: interpreter.SelectMainAccount{Monzo: monzoAPI},
			Read:    interpreter.ReadTransactions{Monzo: monzoAPI},
			Print:   interpreter.PrintTransactions{Output: out},
		},
		Help: func() { fmt.Fprint(os.Stdout, program.Usage()) },
	}
	return cli.Run(context.Background(), args)
}
