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

// ResolveActive returns the active profile. When verify is false (e.g. corral prompt),
// the stored active name is returned without verifying the live session.
func ResolveActive(cfg *config.Config, verify bool) ActiveResult {
	if cfg.Active != "" {
		if _, ok := cfg.Profiles[cfg.Active]; !ok {
			ClearActiveSession(cfg)
			return ActiveResult{Dirty: true}
		}
		if !verify {
			return ActiveResult{Name: cfg.Active}
		}
		return resolveActiveVerified(cfg)
	}
	if !verify {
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
	if sessionMatchesAccounts(meta, fetchAccountsWithSpinner()) {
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
	for name := range cfg.Profiles {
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
