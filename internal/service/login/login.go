// Package login is the IO service for the local OAuth callback and browser.
package login

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os/exec"
	"runtime"
	"time"
)

// Callback is the result of the Monzo redirect.
type Callback struct {
	Code  string
	State string
	Error string
}

// Service listens for the OAuth redirect and can open a browser.
type Service struct {
	server *http.Server
	ln     net.Listener
	ch     chan Callback
}

// Start binds the redirect URI and begins accepting the callback.
func (s *Service) Start(redirectURI string) error {
	redirect, err := url.Parse(redirectURI)
	if err != nil {
		return fmt.Errorf("parse MONZO_REDIRECT_URI: %w", err)
	}
	if redirect.Host == "" {
		return fmt.Errorf("MONZO_REDIRECT_URI must include a host")
	}
	path := redirect.Path
	if path == "" {
		path = "/"
	}
	ln, err := net.Listen("tcp", redirect.Host)
	if err != nil {
		return fmt.Errorf("listen on %s: %w", redirect.Host, err)
	}
	s.ln = ln
	s.ch = make(chan Callback, 1)
	mux := http.NewServeMux()
	mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
		cb := Callback{
			Code:  r.URL.Query().Get("code"),
			State: r.URL.Query().Get("state"),
			Error: r.URL.Query().Get("error"),
		}
		if cb.Error != "" || cb.Code == "" {
			http.Error(w, "login callback rejected", http.StatusBadRequest)
		} else {
			fmt.Fprint(w, "Login received. You can close this tab and return to the terminal.")
		}
		select {
		case s.ch <- cb:
		default:
		}
	})
	s.server = &http.Server{Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	go func() { _ = s.server.Serve(ln) }()
	return nil
}

// Wait blocks until the callback arrives or the timeout expires.
func (s *Service) Wait(ctx context.Context, timeout time.Duration) (Callback, error) {
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	select {
	case cb := <-s.ch:
		return cb, nil
	case <-timer.C:
		return Callback{}, fmt.Errorf("timed out waiting for the OAuth callback")
	case <-ctx.Done():
		return Callback{}, ctx.Err()
	}
}

// Close stops the callback server.
func (s *Service) Close() error {
	if s.server == nil {
		return nil
	}
	return s.server.Close()
}

// OpenBrowser tries to open the auth URL on macOS.
func (s *Service) OpenBrowser(authURL string) {
	if runtime.GOOS != "darwin" {
		return
	}
	_ = exec.Command("open", authURL).Start()
}
