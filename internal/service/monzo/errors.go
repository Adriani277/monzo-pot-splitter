package monzo

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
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
