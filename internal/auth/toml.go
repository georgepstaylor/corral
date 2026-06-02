package auth

import (
	"fmt"
	"os"

	"github.com/georgetaylor/corral/internal/fs"
	"github.com/georgetaylor/corral/internal/paths"
	"github.com/pelletier/go-toml/v2"
)

// Config is Wrangler's user auth file shape (~/.wrangler/config/default.toml).
//
// Only the four fields below are modelled. SaveToPath marshals exactly these,
// so any other key Wrangler may write to default.toml is dropped whenever corral
// rewrites the file in place — most notably on token refresh (see RefreshIfNeeded).
// Wrangler writes only these four today; if that changes, model the new fields
// here or switch the refresh path to a merge-write. Profile snapshots are taken
// with fs.CopyFile (byte-for-byte) and so are unaffected — only the in-place
// rewrite is lossy.
type Config struct {
	OAuthToken     string   `toml:"oauth_token"`
	RefreshToken   string   `toml:"refresh_token"`
	ExpirationTime string   `toml:"expiration_time"`
	Scopes         []string `toml:"scopes"`
}

func ConfigPath() string {
	return paths.WranglerConfig()
}

func Load() (Config, error) {
	return LoadFromPath(ConfigPath())
}

func LoadFromPath(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, err
	}
	var cfg Config
	if err := toml.Unmarshal(data, &cfg); err != nil {
		return Config{}, fmt.Errorf("parse auth config: %w", err)
	}
	return cfg, nil
}

func Save(cfg Config) error {
	return SaveToPath(ConfigPath(), cfg)
}

func SaveToPath(path string, cfg Config) error {
	data, err := toml.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("encode auth config: %w", err)
	}
	return fs.WriteFile(path, data)
}
