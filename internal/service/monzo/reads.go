package monzo

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
)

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
