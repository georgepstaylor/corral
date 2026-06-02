package auth

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestListAccountsForConfig(t *testing.T) {
	t.Setenv("CLOUDFLARE_API_TOKEN", "") // ensure cfg token is used, not an env token
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Bearer in-mem-token" {
			t.Fatalf("Authorization = %q", got)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"success":     true,
			"result":      []map[string]string{{"id": "acc1", "name": "Acme"}},
			"result_info": map[string]int{"page": 1, "total_pages": 1},
		})
	}))
	defer srv.Close()

	old := apiBaseURL
	apiBaseURL = srv.URL
	t.Cleanup(func() { apiBaseURL = old })

	accounts, err := ListAccountsForConfig(Config{OAuthToken: "in-mem-token"})
	if err != nil {
		t.Fatal(err)
	}
	if len(accounts) != 1 || accounts[0].ID != "acc1" {
		t.Fatalf("accounts = %+v", accounts)
	}
}

func TestListAccountsForConfigNotLoggedIn(t *testing.T) {
	t.Setenv("CLOUDFLARE_API_TOKEN", "")
	if _, err := ListAccountsForConfig(Config{}); err == nil {
		t.Fatal("expected error when neither cfg token nor env token is present")
	}
}

func TestRefreshConfigSkipsValidToken(t *testing.T) {
	cfg := Config{
		OAuthToken:     "tok",
		RefreshToken:   "r",
		ExpirationTime: time.Now().UTC().Add(time.Hour).Format(time.RFC3339Nano),
	}
	got, err := RefreshConfig(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if got.OAuthToken != "tok" {
		t.Fatalf("valid token should be returned unchanged, got %+v", got)
	}
}

func TestRefreshConfigRefreshesExpired(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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

	cfg := Config{
		OAuthToken:     "old",
		RefreshToken:   "r",
		ExpirationTime: time.Now().UTC().Add(-time.Hour).Format(time.RFC3339Nano),
		Scopes:         []string{"account:read"},
	}
	got, err := RefreshConfig(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if got.OAuthToken != "new-access" || got.RefreshToken != "new-refresh" {
		t.Fatalf("refreshed config = %+v", got)
	}
}

func TestRefreshConfigExpiredNoRefreshToken(t *testing.T) {
	cfg := Config{
		OAuthToken:     "old",
		ExpirationTime: time.Now().UTC().Add(-time.Hour).Format(time.RFC3339Nano),
	}
	if _, err := RefreshConfig(cfg); err == nil {
		t.Fatal("expected error when expired with no refresh token")
	}
}

// RefreshConfig must not touch the on-disk session (no file I/O).
func TestRefreshConfigDoesNotWriteDisk(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	cfg := Config{
		OAuthToken:     "tok",
		RefreshToken:   "r",
		ExpirationTime: time.Now().UTC().Add(time.Hour).Format(time.RFC3339Nano),
	}
	if _, err := RefreshConfig(cfg); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadFromPath(ConfigPath()); err == nil {
		t.Fatal("RefreshConfig should not have created default.toml")
	}
}
