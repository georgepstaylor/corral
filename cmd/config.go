package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"slices"
	"strings"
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
	Profiles map[string]ProfileMeta `json:"profiles"`
}

func readConfig() (Config, error) {
	data, err := os.ReadFile(configFile())
	if os.IsNotExist(err) {
		return Config{Profiles: map[string]ProfileMeta{}}, nil
	}
	if err != nil {
		return Config{}, err
	}
	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return Config{}, fmt.Errorf("corrupt config at %s — try deleting it and running `wr add`", configFile())
	}
	if cfg.Profiles == nil {
		cfg.Profiles = map[string]ProfileMeta{}
	}
	cfg = sanitizeProfiles(cfg)
	return cfg, nil
}

// sanitizeProfiles removes any profile whose name does not pass ValidateProfileName,
// printing a warning to stderr for each one dropped.
func sanitizeProfiles(cfg Config) Config {
	var bad []string
	for name := range cfg.Profiles {
		if err := ValidateProfileName(name); err != nil {
			bad = append(bad, fmt.Sprintf("%q", name))
			delete(cfg.Profiles, name)
		}
	}
	if len(bad) > 0 {
		slices.Sort(bad)
		fmt.Fprintf(os.Stderr, "wr: ignoring invalid profile names in config: %s\n", strings.Join(bad, ", "))
	}
	return cfg
}

func writeConfig(cfg Config) error {
	if err := os.MkdirAll(configDir(), 0700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(configFile(), data, 0600)
}

func sortedProfileNames(cfg Config) []string {
	names := make([]string, 0, len(cfg.Profiles))
	for n := range cfg.Profiles {
		names = append(names, n)
	}
	slices.Sort(names)
	return names
}
