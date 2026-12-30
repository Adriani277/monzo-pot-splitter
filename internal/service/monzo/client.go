// Package monzo is a read-only HTTP service for the Monzo developer API.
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
