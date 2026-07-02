package config

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"slices"
	"strings"

	"github.com/georgetaylor/corral/internal/fs"
	"github.com/georgetaylor/corral/internal/paths"
)

var validProfileName = regexp.MustCompile(`^[A-Za-z0-9._-]+$`)

// ValidateProfileName returns an error if s is not a safe profile name.
// Valid names contain only letters, digits, dots, hyphens, and underscores,
// and may not be "." or "..".
func ValidateProfileName(s string) error {
	s = strings.TrimSpace(s)
	if s == "" {
		return fmt.Errorf("name cannot be empty")
	}
	if s == "." || s == ".." {
		return fmt.Errorf("name cannot be %q", s)
	}
	if !validProfileName.MatchString(s) {
		return fmt.Errorf("name must contain only letters, numbers, dots, hyphens, and underscores")
	}
	return nil
}

type ProfileMeta struct {
	AccountID string `json:"accountId,omitempty"`
	Browser   string `json:"browser,omitempty"`
}

type Config struct {
	Active      string                 `json:"active,omitempty"`
	Fingerprint string                 `json:"fingerprint,omitempty"`
	Profiles    map[string]ProfileMeta `json:"profiles"`
}

// Read loads the config, warning to stderr about any invalid profile names that
// were dropped. Use ReadQuiet on hot paths (e.g. shell-prompt integration) where
// that warning would be noise.
func Read() (Config, error) { return readConfig(true) }

// ReadQuiet is Read without the dropped-profile warning to stderr.
func ReadQuiet() (Config, error) { return readConfig(false) }

func readConfig(warn bool) (Config, error) {
	data, err := os.ReadFile(paths.ConfigFile())
	if os.IsNotExist(err) {
		return Config{Profiles: map[string]ProfileMeta{}}, nil
	}
	if err != nil {
		return Config{}, err
	}
	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return Config{}, fmt.Errorf("corrupt config at %s — try deleting it and running `corral add`", paths.ConfigFile())
	}
	if cfg.Profiles == nil {
		cfg.Profiles = map[string]ProfileMeta{}
	}
	cfg, dropped := sanitizeProfiles(cfg)
	if warn && len(dropped) > 0 {
		slices.Sort(dropped)
		fmt.Fprintf(os.Stderr, "corral: ignoring invalid profile names in config: %s\n", strings.Join(dropped, ", "))
	}
	cfg = sanitizeActive(cfg)
	return cfg, nil
}

// sanitizeActive clears active session state when the active profile is missing.
func sanitizeActive(cfg Config) Config {
	if cfg.Active == "" {
		return cfg
	}
	if _, ok := cfg.Profiles[cfg.Active]; !ok {
		cfg.Active = ""
		cfg.Fingerprint = ""
	}
	return cfg
}

// sanitizeProfiles removes any profile whose name does not pass ValidateProfileName,
// returning the cleaned config and the quoted names that were dropped (so callers
// can decide whether to surface a warning).
func sanitizeProfiles(cfg Config) (Config, []string) {
	var bad []string
	for name := range cfg.Profiles {
		if err := ValidateProfileName(name); err != nil {
			bad = append(bad, fmt.Sprintf("%q", name))
			delete(cfg.Profiles, name)
		}
	}
	return cfg, bad
}

// Write persists cfg to disk atomically by writing to a temp file in the
// same directory and renaming over the destination. A crash mid-write leaves
// either the previous file intact or the temp file orphaned, never a
// truncated config.
func Write(cfg Config) error {
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return fs.WriteFile(paths.ConfigFile(), data)
}

func SortedNames(cfg Config) []string {
	names := make([]string, 0, len(cfg.Profiles))
	for n := range cfg.Profiles {
		names = append(names, n)
	}
	slices.Sort(names)
	return names
}

// ProfileForAccount returns the name of the profile bound to accountID,
// ignoring the profile named exclude (pass the profile being added/updated).
// It returns "" when accountID is empty or no other profile claims it. Names
// are scanned in sorted order so the result is deterministic.
func ProfileForAccount(cfg Config, accountID, exclude string) string {
	if accountID == "" {
		return ""
	}
	for _, name := range SortedNames(cfg) {
		if name == exclude {
			continue
		}
		if cfg.Profiles[name].AccountID == accountID {
			return name
		}
	}
	return ""
}
