package cmd

import (
	"fmt"
	"os"

	"github.com/charmbracelet/huh"
)

func cmdRm(name string) {
	if name == "" {
		fail("usage: wr rm <name>")
		os.Exit(1)
	}

	if err := ValidateProfileName(name); err != nil {
		fail("invalid profile name: " + err.Error())
		os.Exit(1)
	}

	cfg, err := readConfig()
	if err != nil {
		fail(err.Error())
		os.Exit(1)
	}

	if _, exists := cfg.Profiles[name]; !exists {
		fail(fmt.Sprintf("no profile named %q", name))
		os.Exit(1)
	}

	var confirmed bool
	huh.NewForm(huh.NewGroup( //nolint
		huh.NewConfirm().
			Title(fmt.Sprintf("Remove profile %q?", name)).
			Value(&confirmed),
	)).Run()

	if !confirmed {
		return
	}

	os.Remove(profilePath(name))
	delete(cfg.Profiles, name)

	if err := writeConfig(cfg); err != nil {
		fail("could not save config: " + err.Error())
		os.Exit(1)
	}

	success("Removed " + styleBold.Render(name))
}
