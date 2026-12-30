package monzo

import (
	"encoding/json"
	"time"

	"github.com/Adriani277/monzo-pot-splitter/internal/money"
)

// Tokens is the OAuth token pair used by the client.
type Tokens struct {
	AccessToken  string
	RefreshToken string
	Expiry       time.Time
	UserID       string
	ClientID     string
}

// TokenStore persists tokens across process runs.
type TokenStore interface {
	LoadTokens() (Tokens, error)
	SaveTokens(Tokens) error
}

// WhoAmI is the response from GET /ping/whoami.
type WhoAmI struct {
	Authenticated bool   `json:"authenticated"`
	ClientID      string `json:"client_id"`
	UserID        string `json:"user_id"`
}

// Account is a Monzo account owned by the authorised user.
type Account struct {
	ID          string    `json:"id"`
	Description string    `json:"description"`
	Created     time.Time `json:"created"`
	Type        string    `json:"type"`
	Closed      bool      `json:"closed"`
}

// Balance is the response from GET /balance.
type Balance struct {
	Balance      money.Money `json:"balance"`
	TotalBalance money.Money `json:"total_balance"`
	Currency     string      `json:"currency"`
	SpendToday   money.Money `json:"spend_today"`
}

// Pot is a Monzo pot attached to a Main Account.
type Pot struct {
	ID       string      `json:"id"`
	Name     string      `json:"name"`
	Style    string      `json:"style"`
	Balance  money.Money `json:"balance"`
	Currency string      `json:"currency"`
	Created  time.Time   `json:"created"`
	Updated  time.Time   `json:"updated"`
	Deleted  bool        `json:"deleted"`
}

// Counterparty is the other party on a payment, when Monzo includes it.
type Counterparty struct {
	Name          string `json:"name"`
	AccountNumber string `json:"account_number"`
	SortCode      string `json:"sort_code"`
	UserID        string `json:"user_id"`
}

// Merchant is either a merchant id or an expanded merchant object.
type Merchant struct {
	ID   string
	Name string
}

func (m *Merchant) UnmarshalJSON(data []byte) error {
	if string(data) == "null" || string(data) == `""` {
		return nil
	}
	if data[0] == '"' {
		return json.Unmarshal(data, &m.ID)
	}
	var obj struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}
	if err := json.Unmarshal(data, &obj); err != nil {
		return err
	}
	m.ID = obj.ID
	m.Name = obj.Name
	return nil
}

// Transaction is a movement of funds on an account.
type Transaction struct {
	ID           string            `json:"id"`
	Amount       money.Money       `json:"amount"`
	Currency     string            `json:"currency"`
	Description  string            `json:"description"`
	Created      time.Time         `json:"created"`
	Settled      string            `json:"settled"`
	Category     string            `json:"category"`
	Notes        string            `json:"notes"`
	IsLoad       bool              `json:"is_load"`
	Merchant     *Merchant         `json:"merchant"`
	Counterparty *Counterparty     `json:"counterparty"`
	Metadata     map[string]string `json:"metadata"`
}

// Incoming reports whether this transaction is an incoming payment.
func (t Transaction) Incoming() bool {
	return t.Amount > 0
}

// CounterpartyName is the best available name for the other party.
func (t Transaction) CounterpartyName() string {
	if t.Counterparty != nil && t.Counterparty.Name != "" {
		return t.Counterparty.Name
	}
	if name := t.MerchantName(); name != "" {
		return name
	}
	return ""
}

// MerchantName returns the expanded merchant name when present.
func (t Transaction) MerchantName() string {
	if t.Merchant == nil {
		return ""
	}
	return t.Merchant.Name
}

// ListTransactionsParams controls GET /transactions pagination.
type ListTransactionsParams struct {
	AccountID      string
	Since          string
	Before         string
	Limit          int
	PageSize       int
	ExpandMerchant bool
}
