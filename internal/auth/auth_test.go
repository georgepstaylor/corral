package auth

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestConfigRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "default.toml")
	original := Config{
		OAuthToken:     "access-token",
		RefreshToken:   "refresh-token",
		ExpirationTime: time.Now().UTC().Format(time.RFC3339Nano),
		Scopes:         []string{"account:read", "offline_access"},
	}
	if err := SaveToPath(path, original); err != nil {
		t.Fatal(err)
	}
	loaded, err := LoadFromPath(path)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.OAuthToken != original.OAuthToken {
		t.Fatalf("OAuthToken = %q", loaded.OAuthToken)
	}
	if loaded.RefreshToken != original.RefreshToken {
		t.Fatalf("RefreshToken = %q", loaded.RefreshToken)
	}
	if len(loaded.Scopes) != len(original.Scopes) {
		t.Fatalf("Scopes = %v", loaded.Scopes)
	}
}

func TestGeneratePKCE(t *testing.T) {
	a, err := generatePKCE()
	if err != nil {
		t.Fatal(err)
	}
	b, err := generatePKCE()
	if err != nil {
		t.Fatal(err)
	}
	if a.Verifier == b.Verifier {
		t.Fatal("expected unique verifiers")
	}
	if a.Challenge == a.Verifier {
		t.Fatal("challenge must differ from verifier")
	}
	if len(a.Verifier) < 40 {
		t.Fatalf("verifier too short: %d", len(a.Verifier))
	}
}

func TestBuildAuthURLIncludesOfflineAccess(t *testing.T) {
	url := buildAuthURL(DefaultScopes[:2], "state123", "challenge")
	if !strings.Contains(url, "offline_access") {
		t.Fatalf("auth URL missing offline_access: %s", url)
	}
	if !strings.Contains(url, "code_challenge=challenge") {
		t.Fatal("auth URL missing code_challenge")
	}
}

func TestExchangeRefreshToken(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s", r.Method)
		}
		if err := r.ParseForm(); err != nil {
			t.Fatal(err)
		}
		if r.Form.Get("grant_type") != "refresh_token" {
			t.Fatalf("grant_type = %q", r.Form.Get("grant_type"))
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"access_token":  "new-access",
			"expires_in":    3600,
			"refresh_token": "new-refresh",
			"scope":         "account:read offline_access",
		})
	}))
	defer srv.Close()

	old := tokenURL
	tokenURL = srv.URL
	t.Cleanup(func() { tokenURL = old })

	cfg, err := exchangeRefreshToken("old-refresh")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.OAuthToken != "new-access" {
		t.Fatalf("OAuthToken = %q", cfg.OAuthToken)
	}
	if cfg.RefreshToken != "new-refresh" {
		t.Fatalf("RefreshToken = %q", cfg.RefreshToken)
	}
	if len(cfg.Scopes) != 2 {
		t.Fatalf("Scopes = %v", cfg.Scopes)
	}
}

func TestExchangeRefreshTokenPreservesRefreshWhenOmitted(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"access_token": "new-access",
			"expires_in":   3600,
			"scope":        "account:read",
		})
	}))
	defer srv.Close()

	old := tokenURL
	tokenURL = srv.URL
	t.Cleanup(func() { tokenURL = old })

	cfg, err := exchangeRefreshToken("keep-me")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.RefreshToken != "keep-me" {
		t.Fatalf("RefreshToken = %q; want keep-me", cfg.RefreshToken)
	}
}

func TestIsExpired(t *testing.T) {
	now := time.Now().UTC()
	cases := []struct {
		name string
		cfg  Config
		want bool
	}{
		{"no token", Config{ExpirationTime: now.Add(time.Hour).Format(time.RFC3339Nano)}, true},
		{"no expiry", Config{OAuthToken: "x"}, true},
		{"unparseable expiry", Config{OAuthToken: "x", ExpirationTime: "not-a-time"}, true},
		{"well in the future", Config{OAuthToken: "x", ExpirationTime: now.Add(time.Hour).Format(time.RFC3339Nano)}, false},
		{"already past", Config{OAuthToken: "x", ExpirationTime: now.Add(-time.Hour).Format(time.RFC3339Nano)}, true},
		{"inside skew buffer", Config{OAuthToken: "x", ExpirationTime: now.Add(30 * time.Second).Format(time.RFC3339Nano)}, true},
		{"just outside skew buffer", Config{OAuthToken: "x", ExpirationTime: now.Add(2 * time.Minute).Format(time.RFC3339Nano)}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := isExpired(tc.cfg); got != tc.want {
				t.Fatalf("isExpired = %v; want %v", got, tc.want)
			}
		})
	}
}

func TestRefreshIfNeededSkipsValidToken(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	wranglerDir := filepath.Join(home, ".wrangler", "config")
	if err := os.MkdirAll(wranglerDir, 0700); err != nil {
		t.Fatal(err)
	}
	cfg := Config{
		OAuthToken:     "valid",
		RefreshToken:   "refresh",
		ExpirationTime: time.Now().UTC().Add(time.Hour).Format(time.RFC3339Nano),
		Scopes:         []string{"account:read"},
	}
	if err := SaveToPath(filepath.Join(wranglerDir, "default.toml"), cfg); err != nil {
		t.Fatal(err)
	}

	got, err := RefreshIfNeeded()
	if err != nil {
		t.Fatal(err)
	}
	if got.OAuthToken != "valid" {
		t.Fatalf("OAuthToken = %q", got.OAuthToken)
	}
}

func TestListAccountsWithToken(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/accounts" {
			t.Fatalf("path = %s", r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer test-token" {
			t.Fatalf("Authorization = %q", got)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"success": true,
			"result": []map[string]string{
				{"id": "acc1", "name": "Acme"},
			},
			"result_info": map[string]int{"page": 1, "total_pages": 1},
		})
	}))
	defer srv.Close()

	old := apiBaseURL
	apiBaseURL = srv.URL
	t.Cleanup(func() { apiBaseURL = old })

	accounts, err := listAccountsWithToken("test-token")
	if err != nil {
		t.Fatal(err)
	}
	if len(accounts) != 1 || accounts[0].ID != "acc1" {
		t.Fatalf("accounts = %+v", accounts)
	}
}

func TestOAuthCallbackHandler(t *testing.T) {
	tokenSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"access_token":  "from-code",
			"expires_in":    7200,
			"refresh_token": "from-refresh",
			"scope":         "account:read offline_access",
		})
	}))
	defer tokenSrv.Close()

	old := tokenURL
	tokenURL = tokenSrv.URL
	t.Cleanup(func() { tokenURL = old })

	state := "expected-state"
	verifier := "verifier-value"
	resultCh := make(chan Config, 1)
	errCh := make(chan error, 1)

	mux := http.NewServeMux()
	mux.HandleFunc("/oauth/callback", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Get("state") != state {
			errCh <- fmt.Errorf("state mismatch")
			return
		}
		cfg, err := exchangeAuthCode(q.Get("code"), verifier)
		if err != nil {
			errCh <- err
			return
		}
		resultCh <- cfg
	})

	req := httptest.NewRequest(http.MethodGet, "/oauth/callback?code=abc&state="+state, nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	select {
	case err := <-errCh:
		t.Fatal(err)
	case cfg := <-resultCh:
		if cfg.OAuthToken != "from-code" {
			t.Fatalf("OAuthToken = %q", cfg.OAuthToken)
		}
	default:
		t.Fatal("expected callback to produce config")
	}
}

func TestCheckLoginAllowedRejectsAPIToken(t *testing.T) {
	t.Setenv("CLOUDFLARE_API_TOKEN", "token")
	t.Cleanup(func() { t.Setenv("CLOUDFLARE_API_TOKEN", "") })
	if err := checkLoginAllowed(); err == nil {
		t.Fatal("expected error when CLOUDFLARE_API_TOKEN is set")
	}
}
