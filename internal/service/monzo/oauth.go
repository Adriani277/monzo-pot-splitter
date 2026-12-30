package monzo

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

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
