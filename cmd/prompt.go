package cmd

import (
	"fmt"
	"os"
	"path/filepath"
)

func cmdPrompt() {
	if !inWranglerProject() {
		os.Exit(1)
	}
	cfg, err := readConfig()
	if err != nil {
		os.Exit(1)
	}
	active := activeProfile(cfg)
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
