package cmd

import (
	"os"
	"path/filepath"
)

func configDir() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", "wr")
}

func configFile() string {
	return filepath.Join(configDir(), "config.json")
}

func profilesDir() string {
	return filepath.Join(configDir(), "profiles")
}

func profilePath(name string) string {
	return filepath.Join(profilesDir(), name+".toml")
}

func wranglerConfigPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".wrangler", "config", "default.toml")
}
