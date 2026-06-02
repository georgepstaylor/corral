package auth

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os/exec"
	"runtime"
	"time"
)

// Login runs the Cloudflare OAuth PKCE flow and returns the obtained
// credentials. It does NOT persist them: the caller decides where to write
// (profile snapshot and/or default.toml). Keeping the browser/network wait
// side-effect-free lets callers run it without holding the corral lock.
func Login(browser string) (Config, error) {
	if err := checkLoginAllowed(); err != nil {
		return Config{}, err
	}

	pkce, err := generatePKCE()
	if err != nil {
		return Config{}, fmt.Errorf("generate PKCE: %w", err)
	}
	state, err := generateState()
	if err != nil {
		return Config{}, fmt.Errorf("generate state: %w", err)
	}

	authLink := buildAuthURL(DefaultScopes, state, pkce.Challenge)

	resultCh := make(chan Config, 1)
	errCh := make(chan error, 1)

	mux := http.NewServeMux()
	server := &http.Server{Handler: mux}

	mux.HandleFunc("/oauth/callback", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if errParam := q.Get("error"); errParam != "" {
			http.Redirect(w, r, deniedRedirect, http.StatusTemporaryRedirect)
			errCh <- fmt.Errorf("OAuth consent denied: %s", errParam)
			return
		}
		code := q.Get("code")
		if code == "" {
			http.Error(w, "missing authorization code", http.StatusBadRequest)
			errCh <- fmt.Errorf("OAuth callback missing authorization code")
			return
		}
		if q.Get("state") != state {
			http.Error(w, "invalid state", http.StatusBadRequest)
			errCh <- fmt.Errorf("OAuth state mismatch — possible CSRF")
			return
		}

		cfg, err := exchangeAuthCode(code, pkce.Verifier)
		if err != nil {
			http.Error(w, "token exchange failed", http.StatusBadGateway)
			errCh <- fmt.Errorf("exchange authorization code: %w", err)
			return
		}
		if len(cfg.Scopes) == 0 {
			cfg.Scopes = scopesForAuthURL(DefaultScopes)
		}

		http.Redirect(w, r, grantedRedirect, http.StatusTemporaryRedirect)
		resultCh <- cfg
	})

	listeners, err := listenLoopback(callbackPort)
	if err != nil {
		return Config{}, fmt.Errorf("start OAuth callback server on port %s (is it in use?): %w", callbackPort, err)
	}

	for _, ln := range listeners {
		go func(ln net.Listener) {
			if err := server.Serve(ln); err != nil && err != http.ErrServerClosed {
				errCh <- err
			}
		}(ln)
	}

	fmt.Println("Attempting to login via OAuth…")
	if err := openBrowser(authLink, browser); err != nil {
		fmt.Println("Visit this link to authenticate:", authLink)
	} else if browser == "" {
		fmt.Println("Opening a link in your default browser:", authLink)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	var cfg Config
	select {
	case cfg = <-resultCh:
	case err := <-errCh:
		_ = server.Shutdown(ctx)
		return Config{}, err
	case <-ctx.Done():
		_ = server.Shutdown(ctx)
		return Config{}, fmt.Errorf("timed out waiting for OAuth authorization — try again")
	}

	_ = server.Shutdown(ctx)
	return cfg, nil
}

// listenLoopback binds the OAuth callback port on both the IPv4 and IPv6
// loopback addresses. The redirect URI registered with Cloudflare's OAuth
// client uses "localhost", which a browser may resolve to either 127.0.0.1 or
// ::1; binding both ensures the callback reaches us regardless. It succeeds as
// long as at least one address binds, and only fails when every loopback
// address is unavailable (e.g. the port is already in use).
func listenLoopback(port string) ([]net.Listener, error) {
	hosts := []string{"127.0.0.1", "::1"}
	var listeners []net.Listener
	var lastErr error
	for _, host := range hosts {
		ln, err := net.Listen("tcp", net.JoinHostPort(host, port))
		if err != nil {
			lastErr = err
			continue
		}
		listeners = append(listeners, ln)
	}
	if len(listeners) == 0 {
		return nil, lastErr
	}
	return listeners, nil
}

func openBrowser(link, browser string) error {
	switch runtime.GOOS {
	case "darwin":
		if browser != "" {
			return exec.Command("open", "-a", browser, link).Start()
		}
		return exec.Command("open", link).Start()
	case "windows":
		return exec.Command("rundll32", "url.dll,FileProtocolHandler", link).Start()
	default:
		return exec.Command("xdg-open", link).Start()
	}
}
