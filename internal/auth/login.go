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

// Login runs the Cloudflare OAuth PKCE flow and writes credentials to default.toml.
func Login(browser string) error {
	if err := checkLoginAllowed(); err != nil {
		return err
	}

	pkce, err := generatePKCE()
	if err != nil {
		return fmt.Errorf("generate PKCE: %w", err)
	}
	state, err := generateState()
	if err != nil {
		return fmt.Errorf("generate state: %w", err)
	}

	authLink := buildAuthURL(DefaultScopes, state, pkce.Challenge)

	resultCh := make(chan Config, 1)
	errCh := make(chan error, 1)

	mux := http.NewServeMux()
	server := &http.Server{
		Addr:    net.JoinHostPort(callbackHost, callbackPort),
		Handler: mux,
	}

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

	ln, err := net.Listen("tcp", server.Addr)
	if err != nil {
		return fmt.Errorf("start OAuth callback server on %s (is port %s in use?): %w", server.Addr, callbackPort, err)
	}

	go func() {
		if err := server.Serve(ln); err != nil && err != http.ErrServerClosed {
			errCh <- err
		}
	}()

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
		return err
	case <-ctx.Done():
		_ = server.Shutdown(ctx)
		return fmt.Errorf("timed out waiting for OAuth authorization — try again")
	}

	_ = server.Shutdown(ctx)

	if err := Save(cfg); err != nil {
		return fmt.Errorf("save credentials: %w", err)
	}
	return nil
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
