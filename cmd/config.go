package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"
)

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
	return cfg, nil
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
