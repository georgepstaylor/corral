package config

import (
	"bytes"
	"os"
	"runtime"
	"strings"
	"testing"

	"github.com/georgetaylor/corral/internal/paths"
)

func TestProfileForAccount(t *testing.T) {
	cfg := Config{Profiles: map[string]ProfileMeta{
		"work":     {AccountID: "acc-1"},
		"personal": {AccountID: "acc-2"},
		"nocreds":  {},
	}}

	// Another profile already owns the account.
	if got := ProfileForAccount(cfg, "acc-2", "work"); got != "personal" {
		t.Fatalf("ProfileForAccount(acc-2, work) = %q; want personal", got)
	}
	// Re-adding under the same name that owns it is not a conflict.
	if got := ProfileForAccount(cfg, "acc-1", "work"); got != "" {
		t.Fatalf("ProfileForAccount(acc-1, work) = %q; want \"\"", got)
	}
	// Account not claimed by anyone.
	if got := ProfileForAccount(cfg, "acc-3", "work"); got != "" {
		t.Fatalf("ProfileForAccount(acc-3, work) = %q; want \"\"", got)
	}
	// Empty account never matches (e.g. profiles without a stored AccountID).
	if got := ProfileForAccount(cfg, "", "work"); got != "" {
		t.Fatalf("ProfileForAccount(\"\", work) = %q; want \"\"", got)
	}
}

func TestValidateProfileName(t *testing.T) {
	valid := []string{
		"work",
		"my-profile",
		"v2",
		"personal",
		"prod.cf",
		"acme_corp",
		"A1-x.y_z",
	}
	for _, name := range valid {
		if err := ValidateProfileName(name); err != nil {
			t.Errorf("ValidateProfileName(%q) = %v; want nil", name, err)
		}
	}

	invalid := []struct {
		name string
		desc string
	}{
		{"", "empty"},
		{"  ", "whitespace only"},
		{".", "dot"},
		{"..", "double-dot"},
		{"../x", "path traversal with slash"},
		{"a/b", "forward slash"},
		{"a\\b", "backslash"},
		{"hello world", "space"},
		{"héllo", "non-ASCII"},
		{"foo$bar", "dollar sign"},
		{"foo`bar", "backtick"},
		{"foo\x00bar", "null byte"},
	}
	for _, tc := range invalid {
		if err := ValidateProfileName(tc.name); err == nil {
			t.Errorf("ValidateProfileName(%q) = nil; want error (%s)", tc.name, tc.desc)
		}
	}
}

func TestSanitizeProfiles(t *testing.T) {
	cfg := Config{
		Profiles: map[string]ProfileMeta{
			"good":    {AccountID: "abc"},
			"../evil": {AccountID: "bad"},
			"a/b":     {AccountID: "bad2"},
		},
	}
	out, dropped := sanitizeProfiles(cfg)
	if len(dropped) != 2 {
		t.Errorf("sanitizeProfiles dropped = %v; want 2 names", dropped)
	}
	if _, ok := out.Profiles["good"]; !ok {
		t.Error("sanitizeProfiles dropped valid profile \"good\"")
	}
	if _, ok := out.Profiles["../evil"]; ok {
		t.Error("sanitizeProfiles kept traversal key \"../evil\"")
	}
	if _, ok := out.Profiles["a/b"]; ok {
		t.Error("sanitizeProfiles kept slash key \"a/b\"")
	}
}

func TestSanitizeActive(t *testing.T) {
	cfg := Config{
		Active:      "gone",
		Fingerprint: "abc123",
		Profiles: map[string]ProfileMeta{
			"good": {AccountID: "acc"},
		},
	}
	out := sanitizeActive(cfg)
	if out.Active != "" || out.Fingerprint != "" {
		t.Fatalf("sanitizeActive should clear session for missing profile, got active=%q fingerprint=%q", out.Active, out.Fingerprint)
	}
}

// TestWriteLeavesNoTempFiles asserts that a successful Write doesn't orphan
// the atomic temp file in ConfigDir.
func TestWriteLeavesNoTempFiles(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	cfg := Config{
		Active: "work",
		Profiles: map[string]ProfileMeta{
			"work": {AccountID: "abc"},
		},
	}
	if err := Write(cfg); err != nil {
		t.Fatalf("Write: %v", err)
	}
	entries, err := os.ReadDir(paths.ConfigDir())
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".tmp") {
			t.Errorf("temp file left behind in ConfigDir: %s", e.Name())
		}
	}
	got, err := Read()
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	if got.Active != "work" || got.Profiles["work"].AccountID != "abc" {
		t.Errorf("round trip mismatch: %+v", got)
	}
}

// TestWriteFailurePreservesExisting asserts that a failed atomic write leaves
// the previous config intact instead of truncating it. The failure is induced
// by making ConfigDir read-only so os.CreateTemp inside Write fails.
func TestWriteFailurePreservesExisting(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("dir-mode permissions don't simulate write failure on Windows")
	}
	if os.Geteuid() == 0 {
		t.Skip("root bypasses dir-mode permissions; can't simulate write failure")
	}

	t.Setenv("HOME", t.TempDir())

	orig := Config{
		Active: "work",
		Profiles: map[string]ProfileMeta{
			"work": {AccountID: "original"},
		},
	}
	if err := Write(orig); err != nil {
		t.Fatalf("seed Write: %v", err)
	}
	origBytes, err := os.ReadFile(paths.ConfigFile())
	if err != nil {
		t.Fatalf("read original: %v", err)
	}

	if err := os.Chmod(paths.ConfigDir(), 0500); err != nil {
		t.Fatalf("chmod: %v", err)
	}
	t.Cleanup(func() { _ = os.Chmod(paths.ConfigDir(), 0700) })

	updated := Config{
		Active: "work",
		Profiles: map[string]ProfileMeta{
			"work": {AccountID: "MODIFIED"},
		},
	}
	if err := Write(updated); err == nil {
		t.Fatal("expected Write to fail with read-only ConfigDir")
	}

	if err := os.Chmod(paths.ConfigDir(), 0700); err != nil {
		t.Fatalf("restore chmod: %v", err)
	}

	gotBytes, err := os.ReadFile(paths.ConfigFile())
	if err != nil {
		t.Fatalf("read after failed Write: %v", err)
	}
	if !bytes.Equal(gotBytes, origBytes) {
		t.Errorf("failed Write corrupted existing config\n  before: %s\n  after:  %s", origBytes, gotBytes)
	}
}

// TestWriteRenameFailureCleansTemp asserts that when the final os.Rename fails
// (here forced by making config.json a directory) we don't leave the temp
// file behind.
func TestWriteRenameFailureCleansTemp(t *testing.T) {
	t.Setenv("HOME", t.TempDir())

	if err := os.MkdirAll(paths.ConfigDir(), 0700); err != nil {
		t.Fatalf("mkdir ConfigDir: %v", err)
	}
	if err := os.MkdirAll(paths.ConfigFile(), 0700); err != nil {
		t.Fatalf("mkdir over ConfigFile: %v", err)
	}

	cfg := Config{Profiles: map[string]ProfileMeta{"x": {AccountID: "y"}}}
	if err := Write(cfg); err == nil {
		t.Fatal("expected Write to fail when ConfigFile path is a directory")
	}

	entries, err := os.ReadDir(paths.ConfigDir())
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".tmp") {
			t.Errorf("temp file orphaned after failed Write: %s", e.Name())
		}
	}
}
