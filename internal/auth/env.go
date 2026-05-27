package auth

import (
	"fmt"
	"os"
	"strings"
)

func apiTokenFromEnv() string {
	return strings.TrimSpace(os.Getenv("CLOUDFLARE_API_TOKEN"))
}

func hasAPIKeyFromEnv() bool {
	return strings.TrimSpace(os.Getenv("CLOUDFLARE_API_KEY")) != "" &&
		strings.TrimSpace(os.Getenv("CLOUDFLARE_EMAIL")) != ""
}

func checkLoginAllowed() error {
	if apiTokenFromEnv() != "" {
		return fmt.Errorf("CLOUDFLARE_API_TOKEN is set — unset it to log in via OAuth")
	}
	if hasAPIKeyFromEnv() {
		return fmt.Errorf("CLOUDFLARE_API_KEY and CLOUDFLARE_EMAIL are set — unset them to log in via OAuth")
	}
	return nil
}

func bearerTokenForAPI(cfg Config) (string, error) {
	if t := apiTokenFromEnv(); t != "" {
		return t, nil
	}
	if cfg.OAuthToken != "" {
		return cfg.OAuthToken, nil
	}
	return "", fmt.Errorf("not logged in")
}
