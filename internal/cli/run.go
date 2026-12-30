package cli

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"github.com/Adriani277/monzo-pot-splitter/internal/config"
	"github.com/Adriani277/monzo-pot-splitter/internal/monzo"
	"github.com/Adriani277/monzo-pot-splitter/internal/store"
)

// Run executes a CLI command. args should exclude the program name.
func Run(args []string, stdout, stderr io.Writer) error {
	jsonOut := false
	filtered := make([]string, 0, len(args))
	for _, a := range args {
		if a == "--json" {
			jsonOut = true
			continue
		}
		filtered = append(filtered, a)
	}
	if len(filtered) == 0 || filtered[0] == "help" || filtered[0] == "-h" || filtered[0] == "--help" {
		fmt.Fprint(stdout, usage)
		return nil
	}

	cmd := filtered[0]
	cmdArgs := filtered[1:]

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

	client := monzo.New(&http.Client{Timeout: 30 * time.Second}, tokenAdapter{st}, monzo.NewLimiter(cfg.RatePerSecond, cfg.RateBurst))
	client.ClientID = cfg.ClientID
	client.ClientSecret = cfg.ClientSecret
	client.RedirectURI = cfg.RedirectURI

	ctx := context.Background()
	switch cmd {
	case "login":
		return runLogin(ctx, client, stdout)
	case "logout":
		return runLogout(ctx, client, st, stdout)
	case "whoami":
		return runWhoAmI(ctx, client, stdout, jsonOut)
	case "accounts":
		return runAccounts(ctx, client, stdout, jsonOut)
	case "balance":
		return runBalance(ctx, client, cmdArgs, stdout, jsonOut)
	case "pots":
		return runPots(ctx, client, cmdArgs, stdout, jsonOut)
	case "transactions":
		return runTransactions(ctx, client, cmdArgs, stdout, jsonOut)
	default:
		return fmt.Errorf("unknown command %q\n\n%s", cmd, usage)
	}
}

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

func runLogin(ctx context.Context, client *monzo.Client, stdout io.Writer) error {
	state, err := randomState()
	if err != nil {
		return err
	}
	redirect, err := url.Parse(client.RedirectURI)
	if err != nil {
		return fmt.Errorf("parse MONZO_REDIRECT_URI: %w", err)
	}
	host := redirect.Host
	if host == "" {
		return fmt.Errorf("MONZO_REDIRECT_URI must include a host")
	}
	path := redirect.Path
	if path == "" {
		path = "/"
	}

	ln, err := net.Listen("tcp", host)
	if err != nil {
		return fmt.Errorf("listen on %s: %w", host, err)
	}
	defer ln.Close()

	codeCh := make(chan string, 1)
	errCh := make(chan error, 1)
	mux := http.NewServeMux()
	mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
		if errParam := r.URL.Query().Get("error"); errParam != "" {
			err := fmt.Errorf("monzo login error: %s", errParam)
			http.Error(w, err.Error(), http.StatusBadRequest)
			select {
			case errCh <- err:
			default:
			}
			return
		}
		if err := VerifyState(state, r.URL.Query().Get("state")); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			select {
			case errCh <- err:
			default:
			}
			return
		}
		code := r.URL.Query().Get("code")
		if code == "" {
			err := fmt.Errorf("missing authorization code")
			http.Error(w, err.Error(), http.StatusBadRequest)
			select {
			case errCh <- err:
			default:
			}
			return
		}
		fmt.Fprint(w, "Login received. You can close this tab and return to the terminal.")
		select {
		case codeCh <- code:
		default:
		}
	})
	srv := &http.Server{Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	go func() { _ = srv.Serve(ln) }()
	defer srv.Close()

	authURL := client.AuthorizationURL(state)
	fmt.Fprintf(stdout, "Open this URL to log in to Monzo:\n%s\n\n", authURL)
	fmt.Fprintln(stdout, "Monzo will email you a magic link as part of login. After you finish in the browser, approve access in the Monzo app.")
	openBrowser(authURL)

	var code string
	select {
	case code = <-codeCh:
	case err := <-errCh:
		return err
	case <-time.After(10 * time.Minute):
		return fmt.Errorf("timed out waiting for the OAuth callback")
	}

	if _, err := client.ExchangeCode(ctx, code); err != nil {
		return err
	}
	fmt.Fprintln(stdout, "Tokens saved. Approve access in the Monzo app; waiting until API calls succeed...")
	if err := client.WaitForApproval(ctx, 5*time.Minute, 5*time.Second); err != nil {
		return err
	}
	fmt.Fprintln(stdout, "Login complete. You can now run whoami, accounts, balance, pots and transactions.")
	fmt.Fprintln(stdout, "Note: full transaction history is only available within 5 minutes of authentication; after that Monzo returns the last 90 days.")
	return nil
}

func runLogout(ctx context.Context, client *monzo.Client, st *store.Store, stdout io.Writer) error {
	if err := client.Logout(ctx); err != nil {
		fmt.Fprintf(stdout, "logout request failed (%v); deleting local tokens anyway\n", err)
	}
	if err := st.DeleteTokens(); err != nil {
		return err
	}
	fmt.Fprintln(stdout, "Logged out.")
	return nil
}

func runWhoAmI(ctx context.Context, client *monzo.Client, stdout io.Writer, jsonOut bool) error {
	got, err := client.WhoAmI(ctx)
	if err != nil {
		return err
	}
	if jsonOut {
		return writeJSON(stdout, got)
	}
	fmt.Fprintf(stdout, "Authenticated: %t\nUser ID:       %s\nClient ID:     %s\n", got.Authenticated, got.UserID, got.ClientID)
	return nil
}

func runAccounts(ctx context.Context, client *monzo.Client, stdout io.Writer, jsonOut bool) error {
	accounts, err := client.ListAccounts(ctx, "")
	if err != nil {
		return err
	}
	if jsonOut {
		return writeJSON(stdout, accounts)
	}
	return FormatAccounts(stdout, accounts)
}

func runBalance(ctx context.Context, client *monzo.Client, args []string, stdout io.Writer, jsonOut bool) error {
	accountID, _, _, err := parseAccountFlags(args)
	if err != nil {
		return err
	}
	account, err := resolveAccount(ctx, client, accountID)
	if err != nil {
		return err
	}
	bal, err := client.ReadBalance(ctx, account.ID)
	if err != nil {
		return err
	}
	if jsonOut {
		return writeJSON(stdout, bal)
	}
	fmt.Fprintf(stdout, "Main Account: %s\n", account.ID)
	return FormatBalance(stdout, bal)
}

func runPots(ctx context.Context, client *monzo.Client, args []string, stdout io.Writer, jsonOut bool) error {
	accountID, _, _, err := parseAccountFlags(args)
	if err != nil {
		return err
	}
	account, err := resolveAccount(ctx, client, accountID)
	if err != nil {
		return err
	}
	pots, err := client.ListPots(ctx, account.ID)
	if err != nil {
		return err
	}
	if jsonOut {
		return writeJSON(stdout, pots)
	}
	return FormatPots(stdout, pots)
}

func runTransactions(ctx context.Context, client *monzo.Client, args []string, stdout io.Writer, jsonOut bool) error {
	accountID, sinceFlag, limit, err := parseAccountFlags(args)
	if err != nil {
		return err
	}
	account, err := resolveAccount(ctx, client, accountID)
	if err != nil {
		return err
	}
	since, err := ParseSince(sinceFlag, time.Now())
	if err != nil {
		return err
	}
	txs, err := client.ListTransactions(ctx, monzo.ListTransactionsParams{
		AccountID:      account.ID,
		Since:          since,
		Limit:          limit,
		ExpandMerchant: true,
	})
	if err != nil {
		return err
	}
	if jsonOut {
		return writeJSON(stdout, txs)
	}
	return FormatTransactions(stdout, txs)
}

func resolveAccount(ctx context.Context, client *monzo.Client, accountID string) (monzo.Account, error) {
	accounts, err := client.ListAccounts(ctx, "")
	if err != nil {
		return monzo.Account{}, err
	}
	return DefaultMainAccount(accounts, accountID)
}

func parseAccountFlags(args []string) (accountID, since string, limit int, err error) {
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--account":
			if i+1 >= len(args) {
				return "", "", 0, fmt.Errorf("--account needs a value")
			}
			accountID = args[i+1]
			i++
		case "--since":
			if i+1 >= len(args) {
				return "", "", 0, fmt.Errorf("--since needs a value")
			}
			since = args[i+1]
			i++
		case "--limit":
			if i+1 >= len(args) {
				return "", "", 0, fmt.Errorf("--limit needs a value")
			}
			if _, scanErr := fmt.Sscanf(args[i+1], "%d", &limit); scanErr != nil || limit < 1 {
				return "", "", 0, fmt.Errorf("--limit must be a positive integer")
			}
			i++
		default:
			if strings.HasPrefix(args[i], "--account=") {
				accountID = strings.TrimPrefix(args[i], "--account=")
				continue
			}
			return "", "", 0, fmt.Errorf("unknown flag %q", args[i])
		}
	}
	return accountID, since, limit, nil
}

func writeJSON(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

func randomState() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(b[:]), nil
}

func openBrowser(u string) {
	if runtime.GOOS != "darwin" {
		return
	}
	_ = exec.Command("open", u).Start()
}

type tokenAdapter struct {
	st *store.Store
}

func (a tokenAdapter) LoadTokens() (monzo.Tokens, error) {
	t, err := a.st.LoadTokens()
	if err != nil {
		if errors.Is(err, store.ErrNoTokens) {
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

func (a tokenAdapter) SaveTokens(t monzo.Tokens) error {
	return a.st.SaveTokens(store.Tokens{
		AccessToken:  t.AccessToken,
		RefreshToken: t.RefreshToken,
		Expiry:       t.Expiry,
		UserID:       t.UserID,
		ClientID:     t.ClientID,
	})
}
