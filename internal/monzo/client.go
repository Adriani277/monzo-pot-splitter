// Package monzo is a read-only client for the Monzo developer API.
// It never calls endpoints that move money or change the account. The only
// non-GET calls are POST /oauth2/token (login and refresh) and
// POST /oauth2/logout (invalidate the current access token).
package monzo

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math/rand"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	defaultBaseURL     = "https://api.monzo.com"
	defaultAuthBaseURL = "https://auth.monzo.com"
	defaultMaxAttempts = 5
	refreshSkew        = 5 * time.Minute
	maxPageSize        = 100
)

// APIError is a non-success response from Monzo.
type APIError struct {
	Status  int
	Code    string
	Message string
	Body    string
}

func (e *APIError) Error() string {
	if e.Code != "" {
		return fmt.Sprintf("monzo API %d %s: %s", e.Status, e.Code, e.Message)
	}
	if e.Message != "" {
		return fmt.Sprintf("monzo API %d: %s", e.Status, e.Message)
	}
	return fmt.Sprintf("monzo API %d: %s", e.Status, strings.TrimSpace(e.Body))
}

// Client talks to the Monzo developer API.
type Client struct {
	HTTP         *http.Client
	BaseURL      string
	AuthBaseURL  string
	ClientID     string
	ClientSecret string
	RedirectURI  string
	Tokens       TokenStore
	Limiter      *Limiter
	MaxAttempts  int
	Log          *slog.Logger

	now    func() time.Time
	sleep  func(context.Context, time.Duration) error
	rand   *rand.Rand
	randMu sync.Mutex

	refreshMu sync.Mutex
}

type requestOptions struct {
	auth     bool
	retry    bool
	retry5xx bool
	form     url.Values
	query    url.Values
	rawQuery string
}

// New returns a client pointed at the live Monzo API.
func New(httpClient *http.Client, tokens TokenStore, limiter *Limiter) *Client {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 30 * time.Second}
	}
	if limiter == nil {
		limiter = NewLimiter(1, 5)
	}
	return &Client{
		HTTP:        httpClient,
		BaseURL:     defaultBaseURL,
		AuthBaseURL: defaultAuthBaseURL,
		Tokens:      tokens,
		Limiter:     limiter,
		MaxAttempts: defaultMaxAttempts,
		Log:         slog.Default(),
		now:         time.Now,
		sleep:       sleepContext,
		rand:        rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

// AuthorizationURL builds the Monzo login URL with an unguessable state value.
func (c *Client) AuthorizationURL(state string) string {
	base := c.AuthBaseURL
	if base == "" {
		base = defaultAuthBaseURL
	}
	q := url.Values{}
	q.Set("client_id", c.ClientID)
	q.Set("redirect_uri", c.RedirectURI)
	q.Set("response_type", "code")
	q.Set("state", state)
	return strings.TrimRight(base, "/") + "/?" + q.Encode()
}

// ExchangeCode swaps an authorization code for tokens and persists them.
func (c *Client) ExchangeCode(ctx context.Context, code string) (Tokens, error) {
	form := url.Values{}
	form.Set("grant_type", "authorization_code")
	form.Set("client_id", c.ClientID)
	form.Set("client_secret", c.ClientSecret)
	form.Set("redirect_uri", c.RedirectURI)
	form.Set("code", code)

	var resp tokenResponse
	if err := c.do(ctx, http.MethodPost, "/oauth2/token", requestOptions{
		retry:    true,
		retry5xx: false,
		form:     form,
	}, &resp); err != nil {
		return Tokens{}, err
	}
	tokens := resp.tokens(c.now())
	if err := saveTokensRetry(c.Tokens, tokens); err != nil {
		return Tokens{}, fmt.Errorf("persist tokens: %w", err)
	}
	return tokens, nil
}

// Refresh exchanges the stored refresh token for a new pair and persists
// the new pair before any caller uses it. Refresh tokens are single-use.
func (c *Client) Refresh(ctx context.Context) (Tokens, error) {
	c.refreshMu.Lock()
	defer c.refreshMu.Unlock()
	return c.refreshLocked(ctx)
}

func (c *Client) refreshLocked(ctx context.Context) (Tokens, error) {
	current, err := c.Tokens.LoadTokens()
	if err != nil {
		return Tokens{}, err
	}
	if current.RefreshToken == "" {
		return Tokens{}, errors.New("no refresh token stored; run login again")
	}

	form := url.Values{}
	form.Set("grant_type", "refresh_token")
	form.Set("client_id", c.ClientID)
	form.Set("client_secret", c.ClientSecret)
	form.Set("refresh_token", current.RefreshToken)

	var resp tokenResponse
	if err := c.do(ctx, http.MethodPost, "/oauth2/token", requestOptions{
		retry:    true,
		retry5xx: false,
		form:     form,
	}, &resp); err != nil {
		return Tokens{}, err
	}
	tokens := resp.tokens(c.now())
	if tokens.RefreshToken == "" {
		tokens.RefreshToken = current.RefreshToken
	}
	if tokens.UserID == "" {
		tokens.UserID = current.UserID
	}
	if tokens.ClientID == "" {
		tokens.ClientID = current.ClientID
	}
	if err := saveTokensRetry(c.Tokens, tokens); err != nil {
		return Tokens{}, fmt.Errorf("persist refreshed tokens: %w", err)
	}
	return tokens, nil
}

// Logout invalidates the current access token and is the only non-GET
// call in this read-only slice besides the OAuth token endpoint.
func (c *Client) Logout(ctx context.Context) error {
	return c.do(ctx, http.MethodPost, "/oauth2/logout", requestOptions{
		auth:  true,
		retry: false,
	}, nil)
}

// WhoAmI calls GET /ping/whoami.
func (c *Client) WhoAmI(ctx context.Context) (WhoAmI, error) {
	var out WhoAmI
	err := c.do(ctx, http.MethodGet, "/ping/whoami", requestOptions{auth: true, retry: true, retry5xx: true}, &out)
	return out, err
}

// ListAccounts calls GET /accounts, optionally filtered by account_type.
func (c *Client) ListAccounts(ctx context.Context, accountType string) ([]Account, error) {
	q := url.Values{}
	if accountType != "" {
		q.Set("account_type", accountType)
	}
	var out struct {
		Accounts []Account `json:"accounts"`
	}
	err := c.do(ctx, http.MethodGet, "/accounts", requestOptions{auth: true, retry: true, retry5xx: true, query: q}, &out)
	return out.Accounts, err
}

// ReadBalance calls GET /balance.
func (c *Client) ReadBalance(ctx context.Context, accountID string) (Balance, error) {
	q := url.Values{}
	q.Set("account_id", accountID)
	var out Balance
	err := c.do(ctx, http.MethodGet, "/balance", requestOptions{auth: true, retry: true, retry5xx: true, query: q}, &out)
	return out, err
}

// ListPots calls GET /pots and drops pots marked deleted.
func (c *Client) ListPots(ctx context.Context, accountID string) ([]Pot, error) {
	q := url.Values{}
	q.Set("current_account_id", accountID)
	var out struct {
		Pots []Pot `json:"pots"`
	}
	if err := c.do(ctx, http.MethodGet, "/pots", requestOptions{auth: true, retry: true, retry5xx: true, query: q}, &out); err != nil {
		return nil, err
	}
	pots := make([]Pot, 0, len(out.Pots))
	for _, p := range out.Pots {
		if p.Deleted {
			continue
		}
		pots = append(pots, p)
	}
	return pots, nil
}

// ListTransactions pages GET /transactions using the last transaction id as since.
func (c *Client) ListTransactions(ctx context.Context, p ListTransactionsParams) ([]Transaction, error) {
	pageSize := p.PageSize
	if pageSize <= 0 {
		pageSize = maxPageSize
	}
	if pageSize > maxPageSize {
		pageSize = maxPageSize
	}

	var all []Transaction
	since := p.Since
	for {
		limit := pageSize
		if p.Limit > 0 {
			remain := p.Limit - len(all)
			if remain <= 0 {
				break
			}
			if remain < limit {
				limit = remain
			}
		}

		q := url.Values{}
		q.Set("account_id", p.AccountID)
		q.Set("limit", strconv.Itoa(limit))
		if since != "" {
			q.Set("since", since)
		}
		if p.Before != "" {
			q.Set("before", p.Before)
		}
		raw := q.Encode()
		if p.ExpandMerchant {
			raw += "&expand[]=merchant"
		}

		var out struct {
			Transactions []Transaction `json:"transactions"`
		}
		if err := c.do(ctx, http.MethodGet, "/transactions", requestOptions{
			auth:     true,
			retry:    true,
			retry5xx: true,
			rawQuery: raw,
		}, &out); err != nil {
			return nil, err
		}
		if len(out.Transactions) == 0 {
			break
		}
		all = append(all, out.Transactions...)
		if p.Limit > 0 && len(all) >= p.Limit {
			all = all[:p.Limit]
			break
		}
		if len(out.Transactions) < limit {
			break
		}
		next := out.Transactions[len(out.Transactions)-1].ID
		if next == "" || next == since {
			break
		}
		since = next
	}
	return all, nil
}

// GetTransaction calls GET /transactions/{id}.
func (c *Client) GetTransaction(ctx context.Context, id string, expandMerchant bool) (Transaction, error) {
	raw := ""
	if expandMerchant {
		raw = "expand[]=merchant"
	}
	var out struct {
		Transaction Transaction `json:"transaction"`
	}
	err := c.do(ctx, http.MethodGet, "/transactions/"+url.PathEscape(id), requestOptions{
		auth:     true,
		retry:    true,
		retry5xx: true,
		rawQuery: raw,
	}, &out)
	return out.Transaction, err
}

// WaitForApproval polls until Strong Customer Authentication has been
// approved in the Monzo app. Calls return 403 until then.
func (c *Client) WaitForApproval(ctx context.Context, timeout, interval time.Duration) error {
	if timeout <= 0 {
		timeout = 5 * time.Minute
	}
	if interval <= 0 {
		interval = 5 * time.Second
	}
	deadline := c.now().Add(timeout)
	var last error
	for {
		_, whoErr := c.WhoAmI(ctx)
		if whoErr == nil {
			_, accErr := c.ListAccounts(ctx, "")
			if accErr == nil {
				return nil
			}
			if !isForbidden(accErr) && !isTooManyRequests(accErr) {
				return accErr
			}
			last = accErr
		} else if !isForbidden(whoErr) && !isUnauthorized(whoErr) && !isTooManyRequests(whoErr) {
			return whoErr
		} else {
			last = whoErr
		}

		if !c.now().Before(deadline) {
			if last == nil {
				last = errors.New("timed out waiting for approval in the Monzo app")
			}
			return fmt.Errorf("timed out waiting for approval in the Monzo app: %w", last)
		}
		if err := c.sleep(ctx, interval); err != nil {
			return err
		}
	}
}

func (c *Client) do(ctx context.Context, method, path string, opt requestOptions, dest any) error {
	attempts := c.MaxAttempts
	if attempts <= 0 {
		attempts = defaultMaxAttempts
	}
	if !opt.retry {
		attempts = 1
	}

	refreshed := false
	var lastErr error
	for attempt := 1; attempt <= attempts; attempt++ {
		if c.Limiter != nil {
			if err := c.Limiter.Wait(ctx); err != nil {
				return err
			}
		}

		if opt.auth {
			if err := c.ensureFreshToken(ctx); err != nil {
				return err
			}
		}

		status, header, body, err := c.roundTrip(ctx, method, path, opt)
		if err != nil {
			lastErr = err
			if !opt.retry || !opt.retry5xx || attempt == attempts {
				return err
			}
			wait := c.backoff(attempt, "")
			c.logRetry(method, path, attempt, 0, wait, err)
			if err := c.sleep(ctx, wait); err != nil {
				return err
			}
			continue
		}

		if status >= 200 && status < 300 {
			if dest == nil || len(body) == 0 {
				return nil
			}
			if err := json.Unmarshal(body, dest); err != nil {
				return fmt.Errorf("decode %s %s: %w", method, path, err)
			}
			return nil
		}

		apiErr := parseAPIError(status, body)
		if opt.auth && status == http.StatusUnauthorized && apiErr.Code == "invalid_token" && !refreshed {
			if _, err := c.Refresh(ctx); err != nil {
				return err
			}
			refreshed = true
			attempt--
			continue
		}

		retryable := status == http.StatusTooManyRequests || (opt.retry5xx && status >= 500)
		if !opt.retry || !retryable || attempt == attempts {
			return apiErr
		}
		wait := c.backoff(attempt, header.Get("Retry-After"))
		c.logRetry(method, path, attempt, status, wait, apiErr)
		if err := c.sleep(ctx, wait); err != nil {
			return err
		}
		lastErr = apiErr
	}
	if lastErr != nil {
		return lastErr
	}
	return errors.New("monzo request failed")
}

func (c *Client) ensureFreshToken(ctx context.Context) error {
	tokens, err := c.Tokens.LoadTokens()
	if err != nil {
		return err
	}
	if !tokens.Expiry.IsZero() && c.now().Add(refreshSkew).Before(tokens.Expiry) {
		return nil
	}
	_, err = c.Refresh(ctx)
	return err
}

func (c *Client) roundTrip(ctx context.Context, method, path string, opt requestOptions) (int, http.Header, []byte, error) {
	base := c.BaseURL
	if base == "" {
		base = defaultBaseURL
	}
	u := strings.TrimRight(base, "/") + path
	switch {
	case opt.rawQuery != "":
		u += "?" + opt.rawQuery
	case opt.query != nil && len(opt.query) > 0:
		u += "?" + opt.query.Encode()
	}

	var body io.Reader
	if opt.form != nil {
		body = strings.NewReader(opt.form.Encode())
	}
	req, err := http.NewRequestWithContext(ctx, method, u, body)
	if err != nil {
		return 0, nil, nil, err
	}
	if opt.form != nil {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	if opt.auth {
		tokens, err := c.Tokens.LoadTokens()
		if err != nil {
			return 0, nil, nil, err
		}
		req.Header.Set("Authorization", "Bearer "+tokens.AccessToken)
	}

	httpClient := c.HTTP
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 30 * time.Second}
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return 0, nil, nil, err
	}
	defer resp.Body.Close()
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return resp.StatusCode, resp.Header, nil, err
	}
	return resp.StatusCode, resp.Header, respBody, nil
}

func (c *Client) backoff(attempt int, retryAfter string) time.Duration {
	if d, ok := parseRetryAfter(retryAfter, c.now()); ok {
		return d
	}
	base := time.Second << (attempt - 1)
	if base > 30*time.Second {
		base = 30 * time.Second
	}
	jitter := time.Duration(0)
	if c.rand != nil {
		c.randMu.Lock()
		jitter = time.Duration(c.rand.Int63n(int64(base)/2 + 1))
		c.randMu.Unlock()
	}
	return base + jitter
}

func (c *Client) logRetry(method, path string, attempt, status int, wait time.Duration, err error) {
	log := c.Log
	if log == nil {
		log = slog.Default()
	}
	log.Warn("retrying Monzo request",
		"method", method,
		"path", path,
		"attempt", attempt,
		"status", status,
		"wait", wait.String(),
		"err", err,
	)
}

func parseRetryAfter(v string, now time.Time) (time.Duration, bool) {
	v = strings.TrimSpace(v)
	if v == "" {
		return 0, false
	}
	if secs, err := strconv.Atoi(v); err == nil {
		if secs < 0 {
			return 0, false
		}
		return time.Duration(secs) * time.Second, true
	}
	if t, err := http.ParseTime(v); err == nil {
		d := t.Sub(now)
		if d < 0 {
			d = 0
		}
		return d, true
	}
	return 0, false
}

func parseAPIError(status int, body []byte) *APIError {
	err := &APIError{Status: status, Body: string(body)}
	var payload struct {
		Error   string `json:"error"`
		Code    string `json:"code"`
		Message string `json:"message"`
	}
	if json.Unmarshal(body, &payload) == nil {
		err.Message = payload.Message
		switch {
		case payload.Error != "":
			err.Code = payload.Error
		case payload.Code != "":
			err.Code = payload.Code
		}
	}
	return err
}

func isForbidden(err error) bool {
	var apiErr *APIError
	return errors.As(err, &apiErr) && apiErr.Status == http.StatusForbidden
}

func isUnauthorized(err error) bool {
	var apiErr *APIError
	return errors.As(err, &apiErr) && apiErr.Status == http.StatusUnauthorized
}

func isTooManyRequests(err error) bool {
	var apiErr *APIError
	return errors.As(err, &apiErr) && apiErr.Status == http.StatusTooManyRequests
}

func saveTokensRetry(store TokenStore, tokens Tokens) error {
	var err error
	for i := 0; i < 3; i++ {
		err = store.SaveTokens(tokens)
		if err == nil {
			return nil
		}
	}
	return err
}

type tokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int    `json:"expires_in"`
	TokenType    string `json:"token_type"`
	UserID       string `json:"user_id"`
	ClientID     string `json:"client_id"`
}

func (r tokenResponse) tokens(now time.Time) Tokens {
	expires := r.ExpiresIn
	if expires <= 0 {
		expires = 21600
	}
	return Tokens{
		AccessToken:  r.AccessToken,
		RefreshToken: r.RefreshToken,
		Expiry:       now.Add(time.Duration(expires) * time.Second),
		UserID:       r.UserID,
		ClientID:     r.ClientID,
	}
}
