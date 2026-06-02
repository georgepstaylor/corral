package wrangler

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/georgetaylor/corral/internal/auth"
	"github.com/georgetaylor/corral/internal/config"
)

func TestFingerprintData(t *testing.T) {
	a := fingerprintData([]byte("oauth_token = \"x\"\n"))
	b := fingerprintData([]byte("  oauth_token = \"x\"  \n"))
	if a != b {
		t.Fatalf("fingerprint should ignore surrounding whitespace: %q vs %q", a, b)
	}
	if a == fingerprintData([]byte("oauth_token = \"y\"\n")) {
		t.Fatal("fingerprint should differ for different content")
	}
}

func TestResolveActiveFingerprintFastPath(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	wranglerDir := filepath.Join(home, ".wrangler", "config")
	if err := os.MkdirAll(wranglerDir, 0700); err != nil {
		t.Fatal(err)
	}
	creds := []byte("oauth_token = \"abc\"\n")
	if err := os.WriteFile(filepath.Join(wranglerDir, "default.toml"), creds, 0600); err != nil {
		t.Fatal(err)
	}

	cfg := &config.Config{
		Active:      "work",
		Fingerprint: fingerprintData(creds),
		Profiles: map[string]config.ProfileMeta{
			"work": {AccountID: "acc1"},
		},
	}

	result := ResolveActive(cfg, VerifyFull)
	if result.Name != "work" {
		t.Fatalf("Name = %q; want work", result.Name)
	}
	if result.Drifted || result.Dirty {
		t.Fatalf("expected fast path without drift or dirty, got %+v", result)
	}
}

func TestResolveActiveFingerprintMatch(t *testing.T) {
	creds := writeLiveConfig(t)
	cfg := &config.Config{
		Active:      "work",
		Fingerprint: fingerprintData(creds),
		Profiles: map[string]config.ProfileMeta{
			"work": {AccountID: "acc1"},
		},
	}
	result := ResolveActive(cfg, VerifyFingerprint)
	if result.Name != "work" {
		t.Fatalf("Name = %q; want work", result.Name)
	}
	if result.Drifted || result.Dirty {
		t.Fatalf("fingerprint match should be clean, got %+v", result)
	}
}

// Fingerprint mode must decide locally: a drifted fingerprint reports drift
// WITHOUT consulting the account API (the stub fails if it is ever called).
func TestResolveActiveFingerprintMismatchSkipsNetwork(t *testing.T) {
	writeLiveConfig(t)
	stubFetchAccounts(t, nil, errors.New("network must not be used in fingerprint mode"))
	cfg := &config.Config{
		Active:      "work",
		Fingerprint: "stale",
		Profiles: map[string]config.ProfileMeta{
			"work": {AccountID: "acc1"},
		},
	}
	result := ResolveActive(cfg, VerifyFingerprint)
	if result.Name != "" || !result.Drifted {
		t.Fatalf("expected empty name + drift, got %+v", result)
	}
	if result.Dirty {
		t.Fatal("fingerprint mode must not mark config dirty")
	}
	if cfg.Active != "work" || cfg.Fingerprint != "stale" {
		t.Fatalf("fingerprint mode must not mutate session: active=%q fingerprint=%q", cfg.Active, cfg.Fingerprint)
	}
}

func TestResolveActiveFingerprintMissingLiveConfig(t *testing.T) {
	t.Setenv("HOME", t.TempDir()) // no default.toml under this HOME
	cfg := &config.Config{
		Active:      "work",
		Fingerprint: "anything",
		Profiles: map[string]config.ProfileMeta{
			"work": {AccountID: "acc1"},
		},
	}
	result := ResolveActive(cfg, VerifyFingerprint)
	if result.Name != "" || !result.Drifted {
		t.Fatalf("missing live config should report drift, got %+v", result)
	}
}

func TestResolveActiveLegacyCredentialMatch(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	wranglerDir := filepath.Join(home, ".wrangler", "config")
	profilesDir := filepath.Join(home, ".config", "corral", "profiles")
	if err := os.MkdirAll(wranglerDir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(profilesDir, 0700); err != nil {
		t.Fatal(err)
	}

	creds := []byte("oauth_token = \"legacy\"\n")
	if err := os.WriteFile(filepath.Join(wranglerDir, "default.toml"), creds, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(profilesDir, "legacy.toml"), creds, 0600); err != nil {
		t.Fatal(err)
	}

	cfg := &config.Config{
		Profiles: map[string]config.ProfileMeta{
			"legacy": {AccountID: "acc1"},
		},
	}

	result := ResolveActive(cfg, VerifyFull)
	if result.Name != "legacy" {
		t.Fatalf("Name = %q; want legacy", result.Name)
	}
	if !result.Dirty {
		t.Fatal("expected active session to be recorded")
	}
	if cfg.Active != "legacy" || cfg.Fingerprint == "" {
		t.Fatalf("cfg not updated: active=%q fingerprint=%q", cfg.Active, cfg.Fingerprint)
	}
}

// stubFetchAccounts overrides the account-listing seam for one test.
func stubFetchAccounts(t *testing.T, accounts []auth.Account, err error) {
	t.Helper()
	prev := fetchAccounts
	fetchAccounts = func() ([]auth.Account, error) { return accounts, err }
	t.Cleanup(func() { fetchAccounts = prev })
}

// writeLiveConfig points HOME at a temp dir and writes a default.toml.
func writeLiveConfig(t *testing.T) []byte {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	wranglerDir := filepath.Join(home, ".wrangler", "config")
	if err := os.MkdirAll(wranglerDir, 0700); err != nil {
		t.Fatal(err)
	}
	creds := []byte("oauth_token = \"abc\"\n")
	if err := os.WriteFile(filepath.Join(wranglerDir, "default.toml"), creds, 0600); err != nil {
		t.Fatal(err)
	}
	return creds
}

// Regression: a failed account check must not clear the active profile or report drift.
func TestResolveActiveKeepsPointerWhenUnverifiable(t *testing.T) {
	writeLiveConfig(t)
	stubFetchAccounts(t, nil, errors.New("offline"))

	cfg := &config.Config{
		Active:      "work",
		Fingerprint: "stale", // force past the fingerprint fast path
		Profiles: map[string]config.ProfileMeta{
			"work": {AccountID: "acc1"},
		},
	}

	result := ResolveActive(cfg, VerifyFull)
	if result.Name != "work" {
		t.Fatalf("Name = %q; want work", result.Name)
	}
	if result.Drifted {
		t.Fatal("must not report drift when verification could not be performed")
	}
	if result.Dirty {
		t.Fatal("must not mark config dirty when verification could not be performed")
	}
	if cfg.Active != "work" {
		t.Fatalf("active cleared: %q; want work", cfg.Active)
	}
	if cfg.Fingerprint != "stale" {
		t.Fatalf("fingerprint changed: %q; want stale", cfg.Fingerprint)
	}
}

func TestResolveActiveReFingerprintsOnMatch(t *testing.T) {
	creds := writeLiveConfig(t)
	stubFetchAccounts(t, []auth.Account{{ID: "acc1"}}, nil)

	cfg := &config.Config{
		Active:      "work",
		Fingerprint: "stale",
		Profiles: map[string]config.ProfileMeta{
			"work": {AccountID: "acc1"},
		},
	}

	result := ResolveActive(cfg, VerifyFull)
	if result.Name != "work" || !result.Dirty {
		t.Fatalf("expected work + dirty, got %+v", result)
	}
	if result.Drifted {
		t.Fatal("unexpected drift on a matching account")
	}
	if cfg.Fingerprint != fingerprintData(creds) {
		t.Fatalf("fingerprint not re-synced: %q", cfg.Fingerprint)
	}
}

func TestResolveActiveClearsOnRealMismatch(t *testing.T) {
	writeLiveConfig(t)
	stubFetchAccounts(t, []auth.Account{{ID: "other"}}, nil)

	cfg := &config.Config{
		Active:      "work",
		Fingerprint: "stale",
		Profiles: map[string]config.ProfileMeta{
			"work": {AccountID: "acc1"},
		},
	}

	result := ResolveActive(cfg, VerifyFull)
	if !result.Drifted || !result.Dirty {
		t.Fatalf("expected drift + dirty, got %+v", result)
	}
	if cfg.Active != "" || cfg.Fingerprint != "" {
		t.Fatalf("expected cleared session, got active=%q fingerprint=%q", cfg.Active, cfg.Fingerprint)
	}
}

func TestResolveActiveEmptyAccountIDMatchesAny(t *testing.T) {
	creds := writeLiveConfig(t)
	stubFetchAccounts(t, []auth.Account{{ID: "whatever"}}, nil)

	cfg := &config.Config{
		Active:      "work",
		Fingerprint: "stale",
		Profiles: map[string]config.ProfileMeta{
			"work": {}, // no AccountID
		},
	}

	result := ResolveActive(cfg, VerifyFull)
	if result.Name != "work" || !result.Dirty {
		t.Fatalf("expected work + dirty, got %+v", result)
	}
	if result.Drifted {
		t.Fatal("a profile with no AccountID should match any non-empty account list")
	}
	if cfg.Fingerprint != fingerprintData(creds) {
		t.Fatalf("fingerprint not re-synced: %q", cfg.Fingerprint)
	}
}
