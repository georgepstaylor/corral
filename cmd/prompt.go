package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/georgetaylor/corral/internal/config"
	"github.com/georgetaylor/corral/internal/wrangler"
)

func cmdPrompt() {
	if !inWranglerProject() {
		os.Exit(1)
	}
	cfg, err := config.Read()
	if err != nil {
		os.Exit(1)
	}
	active := wrangler.ActiveProfile(cfg)
	if active == "" {
		os.Exit(1)
	}
	fmt.Print(active)
}

func inWranglerProject() bool {
	dir, err := os.Getwd()
	if err != nil {
		return false
	}
	for {
		for _, name := range []string{"wrangler.toml", "wrangler.jsonc"} {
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
