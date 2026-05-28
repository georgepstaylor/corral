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
	defer acquireLock()()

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

	isActive := cfg.Active == name
	title := fmt.Sprintf("Remove profile %q?", name)
	if isActive {
		title = fmt.Sprintf("Remove active profile %q? This will also log Wrangler out.", name)
	}

	var confirmed bool
	if err := huh.NewForm(huh.NewGroup(
		huh.NewConfirm().
			Title(title).
			Value(&confirmed),
	)).Run(); err != nil {
		ui.Fail("could not show confirmation: " + err.Error())
		os.Exit(1)
	}

	if !confirmed {
		return
	}

	if err := os.Remove(paths.Profile(name)); err != nil && !os.IsNotExist(err) {
		ui.Fail("could not remove credentials file: " + err.Error())
		os.Exit(1)
	}
	delete(cfg.Profiles, name)
	if isActive {
		if err := os.Remove(paths.WranglerConfig()); err != nil && !os.IsNotExist(err) {
			fmt.Fprintln(os.Stderr, ui.StyleMuted.Render("warning: could not clear Wrangler session file: "+err.Error()))
		}
		wrangler.ClearActiveSession(&cfg)
	}

	if err := config.Write(cfg); err != nil {
		ui.Fail("could not save config: " + err.Error())
		os.Exit(1)
	}

	ui.Success("Removed " + ui.StyleBold.Render(name))
}
