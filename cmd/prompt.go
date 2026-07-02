package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/georgetaylor/corral/internal/config"
	"github.com/georgetaylor/corral/internal/wrangler"
)

// cmdPrompt is the shell-prompt integration: it must exit silently (no ✗ output)
// with status 1 when there's nothing to show, so it deliberately calls os.Exit
// rather than returning an error the way the other commands do. It takes no lock
// and defers no cleanup, so os.Exit bypasses nothing. It uses config.ReadQuiet to
// avoid emitting sanitize warnings on every shell render.
func cmdPrompt() {
	if !inWranglerProject() {
		os.Exit(1)
	}
	cfg, err := config.ReadQuiet()
	if err != nil {
		os.Exit(1)
	}
	result := wrangler.ResolveActive(&cfg, wrangler.VerifyFingerprint)
	if result.Name == "" {
		os.Exit(1)
	}
	fmt.Print(result.Name)
}

func inWranglerProject() bool {
	dir, err := os.Getwd()
	if err != nil {
		return false
	}
	for {
		for _, name := range []string{"wrangler.toml", "wrangler.jsonc", "wrangler.json"} {
			if _, err := os.Stat(filepath.Join(dir, name)); err == nil {
				return true
			}
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return false
		}
		dir = parent
	}
}
