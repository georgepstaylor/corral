package wrangler

import (
	"os"
	"path/filepath"
	"testing"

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

	result := ResolveActive(cfg, true)
	if result.Name != "work" {
		t.Fatalf("Name = %q; want work", result.Name)
	}
	if result.Drifted || result.Dirty {
		t.Fatalf("expected fast path without drift or dirty, got %+v", result)
	}
}

func TestResolveActivePromptSkipsVerify(t *testing.T) {
	cfg := &config.Config{
		Active: "work",
		Profiles: map[string]config.ProfileMeta{
			"work": {AccountID: "acc1"},
		},
	}
	result := ResolveActive(cfg, false)
	if result.Name != "work" {
		t.Fatalf("Name = %q; want work", result.Name)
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

	result := ResolveActive(cfg, true)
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
