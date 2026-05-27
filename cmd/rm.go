package cmd

import (
	"fmt"
	"os"

	"github.com/charmbracelet/huh"
	"github.com/georgetaylor/corral/internal/config"
	"github.com/georgetaylor/corral/internal/paths"
	"github.com/georgetaylor/corral/internal/ui"
	"github.com/georgetaylor/corral/internal/wrangler"
)

func cmdRm(name string) {
	if name == "" {
		ui.Fail("usage: corral rm <name>")
		os.Exit(1)
	}

	if err := config.ValidateProfileName(name); err != nil {
		ui.Fail("invalid profile name: " + err.Error())
		os.Exit(1)
	}

	cfg, err := config.Read()
	if err != nil {
		ui.Fail(err.Error())
		os.Exit(1)
	}

	if _, exists := cfg.Profiles[name]; !exists {
		ui.Fail(fmt.Sprintf("no profile named %q", name))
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

	os.Remove(paths.Profile(name))
	delete(cfg.Profiles, name)
	if cfg.Active == name {
		wrangler.ClearActiveSession(&cfg)
	}

	if err := config.Write(cfg); err != nil {
		ui.Fail("could not save config: " + err.Error())
		os.Exit(1)
	}

	ui.Success("Removed " + ui.StyleBold.Render(name))
}
