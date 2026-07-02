package wrangler

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"os"

	"github.com/georgetaylor/corral/internal/config"
	"github.com/georgetaylor/corral/internal/fs"
	"github.com/georgetaylor/corral/internal/paths"
)

// ActiveResult is the resolved active profile and whether config should be saved.
type ActiveResult struct {
	Name    string
	Drifted bool
	Dirty   bool
}

// VerifyMode controls how much ResolveActive trusts the recorded active profile.
type VerifyMode int

const (
	// VerifyFingerprint confirms the live Wrangler config still matches the
	// recorded fingerprint using only a local file read (no network). Used by
	// `corral prompt`, which runs on every shell render and must stay fast.
	VerifyFingerprint VerifyMode = iota
	// VerifyFull additionally re-checks the account via the Cloudflare API when
	// the fingerprint has drifted. Used by use/which/ls.
	VerifyFull
)

// SetActiveSession records name as the active profile and fingerprints the live Wrangler config.
func SetActiveSession(cfg *config.Config, name string) error {
	fp, err := WranglerConfigFingerprint()
	if err != nil {
		return err
	}
	cfg.Active = name
	cfg.Fingerprint = fp
	return nil
}

// ClearActiveSession removes recorded active profile state.
func ClearActiveSession(cfg *config.Config) {
	cfg.Active = ""
	cfg.Fingerprint = ""
}

// ResolveActive returns the active profile, verifying the live session to the
// degree requested by mode (see VerifyMode).
func ResolveActive(cfg *config.Config, mode VerifyMode) ActiveResult {
	if cfg.Active != "" {
		if _, ok := cfg.Profiles[cfg.Active]; !ok {
			ClearActiveSession(cfg)
			return ActiveResult{Dirty: true}
		}
		if mode == VerifyFingerprint {
			return resolveActiveFingerprint(cfg)
		}
		return resolveActiveVerified(cfg)
	}
	if mode == VerifyFingerprint {
		return ActiveResult{}
	}
	name := matchProfileByCredentials(*cfg)
	if name == "" {
		return ActiveResult{}
	}
	if err := SetActiveSession(cfg, name); err != nil {
		return ActiveResult{}
	}
	return ActiveResult{Name: name, Dirty: true}
}

// resolveActiveFingerprint confirms the live Wrangler config still matches the
// recorded fingerprint with a local read only — no network, no mutation. A
// mismatch (or a missing/unreadable live config) reports drift so a read-only
// caller like `corral prompt` shows nothing rather than a stale profile name.
func resolveActiveFingerprint(cfg *config.Config) ActiveResult {
	data, err := os.ReadFile(paths.WranglerConfig())
	if err != nil {
		return ActiveResult{Drifted: true}
	}
	if fingerprintData(data) == cfg.Fingerprint {
		return ActiveResult{Name: cfg.Active}
	}
	return ActiveResult{Drifted: true}
}

func resolveActiveVerified(cfg *config.Config) ActiveResult {
	name := cfg.Active
	data, err := os.ReadFile(paths.WranglerConfig())
	if err != nil {
		ClearActiveSession(cfg)
		return ActiveResult{Drifted: true, Dirty: true}
	}
	fp := fingerprintData(data)
	if fp == cfg.Fingerprint {
		return ActiveResult{Name: name}
	}

	meta := cfg.Profiles[name]
	accounts, err := fetchAccounts()
	if err != nil {
		// Couldn't verify (offline?) — keep the active profile rather than
		// clearing it or reporting drift. Fingerprint stays stale to re-check later.
		return ActiveResult{Name: name}
	}
	if sessionMatchesAccounts(meta, accounts) {
		cfg.Fingerprint = fp
		_ = fs.WriteFile(paths.Profile(name), data) // keep snapshot in sync; best-effort
		return ActiveResult{Name: name, Dirty: true}
	}

	ClearActiveSession(cfg)
	return ActiveResult{Drifted: true, Dirty: true}
}

func fingerprintData(data []byte) string {
	sum := sha256.Sum256(bytes.TrimSpace(data))
	return hex.EncodeToString(sum[:])
}

// WranglerConfigFingerprint returns a SHA-256 hex digest of the live Wrangler config file.
func WranglerConfigFingerprint() (string, error) {
	data, err := os.ReadFile(paths.WranglerConfig())
	if err != nil {
		return "", err
	}
	return fingerprintData(data), nil
}

func matchProfileByCredentials(cfg config.Config) string {
	current, err := os.ReadFile(paths.WranglerConfig())
	if err != nil {
		return ""
	}
	current = bytes.TrimSpace(current)
	// Iterate in sorted order so detection is deterministic when two profiles
	// happen to share identical credentials (e.g. two accounts under one login).
	for _, name := range config.SortedNames(cfg) {
		stored, err := os.ReadFile(paths.Profile(name))
		if err != nil {
			continue
		}
		if bytes.Equal(current, bytes.TrimSpace(stored)) {
			return name
		}
	}
	return ""
}
