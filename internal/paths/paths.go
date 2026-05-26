package paths

import (
	"os"
	"path/filepath"
)

func ConfigDir() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", "corral")
}

func ConfigFile() string {
	return filepath.Join(ConfigDir(), "config.json")
}

func ProfilesDir() string {
	return filepath.Join(ConfigDir(), "profiles")
}

func Profile(name string) string {
	return filepath.Join(ProfilesDir(), name+".toml")
}

func WranglerConfig() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".wrangler", "config", "default.toml")
}
