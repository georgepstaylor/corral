package auth

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/georgetaylor/corral/internal/paths"
	"github.com/pelletier/go-toml/v2"
)

// Config is Wrangler's user auth file shape (~/.wrangler/config/default.toml).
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
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	data, err := toml.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("encode auth config: %w", err)
	}
	return os.WriteFile(path, data, 0600)
}
