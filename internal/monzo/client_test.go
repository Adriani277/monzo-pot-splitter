package monzo

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Adriani277/monzo-pot-splitter/internal/store"
)

func TestListTransactionsPaginatesWithLastID(t *testing.T) {
	t.Parallel()

	var mu sync.Mutex
	var sinces []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/transactions" {
			http.NotFound(w, r)
			return
		}
		if got := r.URL.Query().Get("limit"); got != "100" && got != "2" {
			t.Errorf("limit = %q", got)
		}
		mu.Lock()
		sinces = append(sinces, r.URL.Query().Get("since"))
		mu.Unlock()

		switch r.URL.Query().Get("since") {
		case "2026-12-01T00:00:00Z":
			writeJSON(w, map[string]any{"transactions": []map[string]any{
				{"id": "tx_1", "amount": 100, "description": "one", "created": "2026-12-02T00:00:00Z"},
				{"id": "tx_2", "amount": 200, "description": "two", "created": "2026-12-03T00:00:00Z"},
			}})
		case "tx_2":
			writeJSON(w, map[string]any{"transactions": []map[string]any{
				{"id": "tx_3", "amount": 300, "description": "three", "created": "2026-12-04T00:00:00Z"},
			}})
		default:
			t.Errorf("unexpected since %q", r.URL.Query().Get("since"))
			writeJSON(w, map[string]any{"transactions": []any{}})
		}
	}))
	t.Cleanup(srv.Close)

	client := testClient(t, srv, Tokens{
		AccessToken:  "access",
		RefreshToken: "refresh",
		Expiry:       time.Now().Add(time.Hour),
		UserID:       "user",
		ClientID:     "client",
	})

	txs, err := client.ListTransactions(context.Background(), ListTransactionsParams{
		AccountID: "acc_1",
		Since:     "2026-12-01T00:00:00Z",
		PageSize:  2,
	})
	if err != nil {
		t.Fatalf("ListTransactions: %v", err)
	}
	if len(txs) != 3 {
		t.Fatalf("got %d transactions, want 3", len(txs))
	}
	if txs[2].ID != "tx_3" {
		t.Fatalf("last id = %q", txs[2].ID)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(sinces) != 2 || sinces[0] != "2026-12-01T00:00:00Z" || sinces[1] != "tx_2" {
		t.Fatalf("pagination since values = %v", sinces)
	}
}

func TestRefreshRotatesAndPersistsBeforeUse(t *testing.T) {
	t.Parallel()

	var mu sync.Mutex
	refreshCalls := 0
	var seenAuth []string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/oauth2/token":
			body, _ := io.ReadAll(r.Body)
			values, _ := url.ParseQuery(string(body))
			if values.Get("grant_type") != "refresh_token" {
				t.Errorf("grant_type = %q", values.Get("grant_type"))
			}
			if values.Get("refresh_token") != "refresh-1" {
				t.Errorf("refresh_token = %q", values.Get("refresh_token"))
			}
			mu.Lock()
			refreshCalls++
			mu.Unlock()
			writeJSON(w, map[string]any{
				"access_token":  "access-2",
				"refresh_token": "refresh-2",
				"expires_in":    21600,
				"token_type":    "Bearer",
				"user_id":       "user",
				"client_id":     "client",
			})
		case "/ping/whoami":
			mu.Lock()
			seenAuth = append(seenAuth, r.Header.Get("Authorization"))
			mu.Unlock()
			writeJSON(w, map[string]any{"authenticated": true, "client_id": "client", "user_id": "user"})
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)

	tokens := newMemoryTokens(Tokens{
		AccessToken:  "access-1",
		RefreshToken: "refresh-1",
		Expiry:       time.Now().Add(2 * time.Minute),
		UserID:       "user",
		ClientID:     "client",
	})
	client := testClientWithStore(t, srv, tokens)

	if _, err := client.WhoAmI(context.Background()); err != nil {
		t.Fatalf("WhoAmI: %v", err)
	}

	got, err := tokens.LoadTokens()
	if err != nil {
		t.Fatalf("LoadTokens: %v", err)
	}
	if got.AccessToken != "access-2" || got.RefreshToken != "refresh-2" {
		t.Fatalf("stored tokens = %+v, want rotated pair", got)
	}
	mu.Lock()
	defer mu.Unlock()
	if refreshCalls != 1 {
		t.Fatalf("refreshCalls = %d, want 1", refreshCalls)
	}
	if len(seenAuth) != 1 || seenAuth[0] != "Bearer access-2" {
		t.Fatalf("whoami auth = %v, want Bearer access-2", seenAuth)
	}
}

func TestRefreshOnInvalidTokenOnce(t *testing.T) {
	t.Parallel()

	var whoamiCalls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/oauth2/token":
			writeJSON(w, map[string]any{
				"access_token":  "access-2",
				"refresh_token": "refresh-2",
				"expires_in":    21600,
				"user_id":       "user",
				"client_id":     "client",
			})
		case "/ping/whoami":
			n := whoamiCalls.Add(1)
			if n == 1 {
				w.WriteHeader(http.StatusUnauthorized)
				writeJSON(w, map[string]any{"error": "invalid_token"})
				return
			}
			if r.Header.Get("Authorization") != "Bearer access-2" {
				t.Errorf("retry auth = %q", r.Header.Get("Authorization"))
			}
			writeJSON(w, map[string]any{"authenticated": true, "client_id": "client", "user_id": "user"})
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)

	tokens := newMemoryTokens(Tokens{
		AccessToken:  "access-1",
		RefreshToken: "refresh-1",
		Expiry:       time.Now().Add(time.Hour),
		UserID:       "user",
		ClientID:     "client",
	})
	client := testClientWithStore(t, srv, tokens)

	if _, err := client.WhoAmI(context.Background()); err != nil {
		t.Fatalf("WhoAmI: %v", err)
	}
	if whoamiCalls.Load() != 2 {
		t.Fatalf("whoamiCalls = %d, want 2", whoamiCalls.Load())
	}
}

func TestRetry429HonoursRetryAfter(t *testing.T) {
	t.Parallel()

	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := calls.Add(1)
		if n == 1 {
			w.Header().Set("Retry-After", "2")
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(`{"message":"rate limited"}`))
			return
		}
		writeJSON(w, map[string]any{"authenticated": true, "client_id": "client", "user_id": "user"})
	}))
	t.Cleanup(srv.Close)

	var slept []time.Duration
	client := testClient(t, srv, Tokens{
		AccessToken:  "access",
		RefreshToken: "refresh",
		Expiry:       time.Now().Add(time.Hour),
		UserID:       "user",
		ClientID:     "client",
	})
	client.sleep = func(ctx context.Context, d time.Duration) error {
		slept = append(slept, d)
		return nil
	}

	if _, err := client.WhoAmI(context.Background()); err != nil {
		t.Fatalf("WhoAmI: %v", err)
	}
	if calls.Load() != 2 {
		t.Fatalf("calls = %d, want 2", calls.Load())
	}
	if len(slept) != 1 || slept[0] != 2*time.Second {
		t.Fatalf("slept = %v, want [2s] from Retry-After", slept)
	}
}

func TestRetries5xxThenStopsAtMaxAttempts(t *testing.T) {
	t.Parallel()

	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"message":"whoopsie"}`))
	}))
	t.Cleanup(srv.Close)

	client := testClient(t, srv, Tokens{
		AccessToken:  "access",
		RefreshToken: "refresh",
		Expiry:       time.Now().Add(time.Hour),
		UserID:       "user",
		ClientID:     "client",
	})
	client.MaxAttempts = 5

	if _, err := client.WhoAmI(context.Background()); err == nil {
		t.Fatal("expected error after max attempts")
	}
	if calls.Load() != 5 {
		t.Fatalf("calls = %d, want 5", calls.Load())
	}
}

func TestTokenGrantDoesNotRetry5xx(t *testing.T) {
	t.Parallel()

	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"message":"whoopsie"}`))
	}))
	t.Cleanup(srv.Close)

	client := testClientWithStore(t, srv, newMemoryTokens(Tokens{}))
	if _, err := client.ExchangeCode(context.Background(), "code-1"); err == nil {
		t.Fatal("expected error")
	}
	if calls.Load() != 1 {
		t.Fatalf("calls = %d, want 1 so a single-use code is not reused", calls.Load())
	}
}

func TestDoesNotRetryOther4xx(t *testing.T) {
	t.Parallel()

	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"message":"bad"}`))
	}))
	t.Cleanup(srv.Close)

	client := testClient(t, srv, Tokens{
		AccessToken:  "access",
		RefreshToken: "refresh",
		Expiry:       time.Now().Add(time.Hour),
		UserID:       "user",
		ClientID:     "client",
	})
	client.sleep = func(ctx context.Context, d time.Duration) error {
		t.Fatalf("should not sleep on 400, slept %v", d)
		return nil
	}

	if _, err := client.WhoAmI(context.Background()); err == nil {
		t.Fatal("expected error")
	}
	if calls.Load() != 1 {
		t.Fatalf("calls = %d, want 1", calls.Load())
	}
}

func TestWaitForApprovalPollsUntilAccountsWork(t *testing.T) {
	t.Parallel()

	var accountsCalls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/ping/whoami":
			writeJSON(w, map[string]any{"authenticated": true, "client_id": "client", "user_id": "user"})
		case "/accounts":
			n := accountsCalls.Add(1)
			if n < 3 {
				w.WriteHeader(http.StatusForbidden)
				_, _ = w.Write([]byte(`{"message":"insufficient permissions"}`))
				return
			}
			writeJSON(w, map[string]any{"accounts": []map[string]any{
				{"id": "acc_1", "type": "uk_retail", "closed": false},
			}})
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)

	var slept []time.Duration
	client := testClient(t, srv, Tokens{
		AccessToken:  "access",
		RefreshToken: "refresh",
		Expiry:       time.Now().Add(time.Hour),
		UserID:       "user",
		ClientID:     "client",
	})
	client.sleep = func(ctx context.Context, d time.Duration) error {
		slept = append(slept, d)
		return nil
	}

	if err := client.WaitForApproval(context.Background(), 5*time.Minute, 5*time.Second); err != nil {
		t.Fatalf("WaitForApproval: %v", err)
	}
	if accountsCalls.Load() != 3 {
		t.Fatalf("accountsCalls = %d, want 3", accountsCalls.Load())
	}
	if len(slept) != 2 {
		t.Fatalf("slept %d times, want 2", len(slept))
	}
	for _, d := range slept {
		if d != 5*time.Second {
			t.Fatalf("poll interval = %v, want 5s", d)
		}
	}
}

func TestPotsExcludeDeleted(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/pots" {
			http.NotFound(w, r)
			return
		}
		if r.URL.Query().Get("current_account_id") != "acc_1" {
			t.Errorf("current_account_id = %q", r.URL.Query().Get("current_account_id"))
		}
		writeJSON(w, map[string]any{"pots": []map[string]any{
			{"id": "pot_1", "name": "Bills", "balance": 1000, "deleted": false},
			{"id": "pot_2", "name": "Old", "balance": 0, "deleted": true},
		}})
	}))
	t.Cleanup(srv.Close)

	client := testClient(t, srv, Tokens{
		AccessToken:  "access",
		RefreshToken: "refresh",
		Expiry:       time.Now().Add(time.Hour),
		UserID:       "user",
		ClientID:     "client",
	})

	pots, err := client.ListPots(context.Background(), "acc_1")
	if err != nil {
		t.Fatalf("ListPots: %v", err)
	}
	if len(pots) != 1 || pots[0].ID != "pot_1" {
		t.Fatalf("pots = %+v, want only pot_1", pots)
	}
}

func TestAuthURLIncludesState(t *testing.T) {
	t.Parallel()

	client := &Client{
		AuthBaseURL: "https://auth.monzo.com",
		ClientID:    "client_abc",
		RedirectURI: "http://localhost:8080/callback",
	}
	got := client.AuthorizationURL("state-xyz")
	u, err := url.Parse(got)
	if err != nil {
		t.Fatal(err)
	}
	q := u.Query()
	if q.Get("client_id") != "client_abc" || q.Get("redirect_uri") != "http://localhost:8080/callback" || q.Get("response_type") != "code" || q.Get("state") != "state-xyz" {
		t.Fatalf("auth url query = %v", q)
	}
}

func TestExchangeCode(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/oauth2/token" {
			http.NotFound(w, r)
			return
		}
		body, _ := io.ReadAll(r.Body)
		values, _ := url.ParseQuery(string(body))
		if values.Get("grant_type") != "authorization_code" || values.Get("code") != "code-1" {
			t.Errorf("form = %v", values)
		}
		writeJSON(w, map[string]any{
			"access_token":  "access",
			"refresh_token": "refresh",
			"expires_in":    21600,
			"user_id":       "user",
			"client_id":     "client",
		})
	}))
	t.Cleanup(srv.Close)

	tokens := newMemoryTokens(Tokens{})
	client := testClientWithStore(t, srv, tokens)
	got, err := client.ExchangeCode(context.Background(), "code-1")
	if err != nil {
		t.Fatalf("ExchangeCode: %v", err)
	}
	if got.AccessToken != "access" || got.RefreshToken != "refresh" {
		t.Fatalf("tokens = %+v", got)
	}
}

func TestGetTransactionExpandMerchant(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/transactions/tx_1" {
			http.NotFound(w, r)
			return
		}
		if !strings.Contains(r.URL.RawQuery, "expand[]=merchant") {
			t.Errorf("query = %q, want expand[]=merchant", r.URL.RawQuery)
		}
		writeJSON(w, map[string]any{"transaction": map[string]any{
			"id":     "tx_1",
			"amount": -510,
			"merchant": map[string]any{
				"id":   "merch_1",
				"name": "Deli",
			},
		}})
	}))
	t.Cleanup(srv.Close)

	client := testClient(t, srv, Tokens{
		AccessToken:  "access",
		RefreshToken: "refresh",
		Expiry:       time.Now().Add(time.Hour),
		UserID:       "user",
		ClientID:     "client",
	})
	tx, err := client.GetTransaction(context.Background(), "tx_1", true)
	if err != nil {
		t.Fatalf("GetTransaction: %v", err)
	}
	if tx.MerchantName() != "Deli" {
		t.Fatalf("merchant = %q", tx.MerchantName())
	}
	if tx.Amount != -510 {
		t.Fatalf("amount = %d", tx.Amount)
	}
}

type memoryTokens struct {
	mu     sync.Mutex
	tokens Tokens
	empty  bool
}

func newMemoryTokens(t Tokens) *memoryTokens {
	return &memoryTokens{tokens: t, empty: t.AccessToken == ""}
}

func (m *memoryTokens) LoadTokens() (Tokens, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.empty {
		return Tokens{}, store.ErrNoTokens
	}
	return m.tokens, nil
}

func (m *memoryTokens) SaveTokens(t Tokens) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.tokens = t
	m.empty = false
	return nil
}

func testClient(t *testing.T, srv *httptest.Server, tokens Tokens) *Client {
	t.Helper()
	return testClientWithStore(t, srv, newMemoryTokens(tokens))
}

func testClientWithStore(t *testing.T, srv *httptest.Server, tokens TokenStore) *Client {
	t.Helper()
	lim := NewLimiter(1000, 1000)
	return &Client{
		HTTP:         srv.Client(),
		BaseURL:      srv.URL,
		AuthBaseURL:  "https://auth.monzo.com",
		ClientID:     "client",
		ClientSecret: "secret",
		RedirectURI:  "http://localhost:8080/callback",
		Tokens:       tokens,
		Limiter:      lim,
		MaxAttempts:  5,
		now:          time.Now,
		sleep:        func(ctx context.Context, d time.Duration) error { return nil },
	}
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}
