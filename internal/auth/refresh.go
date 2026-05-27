package auth

import (
	"fmt"
	"os"
)

// RefreshIfNeeded loads the live Wrangler auth config, refreshes expired tokens, and writes back when rotated.
func RefreshIfNeeded() (Config, error) {
	cfg, err := Load()
	if err != nil {
		if os.IsNotExist(err) {
			return Config{}, fmt.Errorf("not logged in")
		}
		return Config{}, err
	}
	if !isExpired(cfg) {
		return cfg, nil
	}
	if cfg.RefreshToken == "" {
		return Config{}, fmt.Errorf("session expired — run `corral use --reauth` or `corral add` to log in again")
	}

	refreshed, err := exchangeRefreshToken(cfg.RefreshToken)
	if err != nil {
		return Config{}, err
	}
	if len(refreshed.Scopes) == 0 && len(cfg.Scopes) > 0 {
		refreshed.Scopes = cfg.Scopes
	}
	if err := Save(refreshed); err != nil {
		return Config{}, fmt.Errorf("save refreshed credentials: %w", err)
	}
	return refreshed, nil
}
