package cmd

import (
	"fmt"
	"os"

	"github.com/georgetaylor/corral/internal/config"
	"github.com/georgetaylor/corral/internal/ui"
	"github.com/georgetaylor/corral/internal/wrangler"
)

func cmdUse(browser, query string, reauth bool) {
	cfg, err := config.Read()
	if err != nil {
		ui.Fail(err.Error())
		os.Exit(1)
	}

	if len(cfg.Profiles) == 0 {
		fmt.Println(ui.StyleMuted.Render("No profiles yet — run") + " " + ui.StyleAccent.Render("corral add") + ui.StyleMuted.Render(" to create one."))
		return
	}

	// Picker highlight only. This runs unlocked, so we don't persist any
	// drift/refresh it detects — the switch below establishes the authoritative
	// active state under the lock.
	active := wrangler.ResolveActive(&cfg, wrangler.VerifyFull).Name

	chosen, quit := ui.RunPicker(cfg, active, query)
	if quit || chosen == "" {
		return
	}

	meta := cfg.Profiles[chosen]
	if browser != "" {
		meta.Browser = browser
	}

	// OAuth and session validation happen here, without the lock held.
	creds, updatedMeta, err := wrangler.PrepareSwitch(chosen, meta, reauth)
	if err != nil {
		ui.Fail(err.Error())
		os.Exit(1)
	}

	// Commit: take the exclusive lock only for the writes, re-reading the
	// authoritative config in case it changed while we were prompting.
	release := acquireLock()
	defer release()

	cfg, err = config.Read()
	if err != nil {
		ui.Fail(err.Error())
		os.Exit(1)
	}
	if _, ok := cfg.Profiles[chosen]; !ok {
		ui.Fail(fmt.Sprintf("profile %q was removed while switching", chosen))
		os.Exit(1)
	}

	if err := wrangler.InstallCredentials(chosen, creds); err != nil {
		ui.Fail(err.Error())
		os.Exit(1)
	}
	cfg.Profiles[chosen] = updatedMeta
	if err := wrangler.SetActiveSession(&cfg, chosen); err != nil {
		ui.Fail("could not record active profile: " + err.Error())
		os.Exit(1)
	}
	if err := config.Write(cfg); err != nil {
		ui.Fail("could not save config: " + err.Error())
		os.Exit(1)
	}

	ui.Success("Switched to " + ui.StyleBold.Render(chosen))
}
