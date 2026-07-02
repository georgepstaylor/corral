package cmd

import (
	"errors"
	"fmt"

	"github.com/georgetaylor/corral/internal/config"
	"github.com/georgetaylor/corral/internal/ui"
	"github.com/georgetaylor/corral/internal/wrangler"
)

func cmdUse(browser, query string, reauth bool) error {
	cfg, err := config.Read()
	if err != nil {
		return err
	}

	if len(cfg.Profiles) == 0 {
		fmt.Println(ui.StyleMuted.Render("No profiles yet — run") + " " + ui.StyleAccent.Render("corral add") + ui.StyleMuted.Render(" to create one."))
		return nil
	}

	// Picker highlight only. This runs unlocked, so we don't persist any
	// drift/refresh it detects — the switch below establishes the authoritative
	// active state under the lock.
	active := wrangler.ResolveActive(&cfg, wrangler.VerifyFull).Name

	chosen, quit := ui.RunPicker(cfg, active, query)
	if quit || chosen == "" {
		return nil
	}

	meta := cfg.Profiles[chosen]
	if browser != "" {
		meta.Browser = browser
	}

	// OAuth and session validation happen here, without the lock held.
	creds, updatedMeta, err := wrangler.PrepareSwitch(chosen, meta, reauth)
	if err != nil {
		return err
	}

	// Commit: take the exclusive lock only for the writes, re-reading the
	// authoritative config in case it changed while we were prompting.
	release, err := acquireLock()
	if err != nil {
		return err
	}
	defer release()

	cfg, err = config.Read()
	if err != nil {
		return err
	}
	if _, ok := cfg.Profiles[chosen]; !ok {
		return fmt.Errorf("profile %q was removed while switching", chosen)
	}

	if err := wrangler.InstallCredentials(chosen, creds); err != nil {
		return err
	}
	cfg.Profiles[chosen] = updatedMeta
	if err := wrangler.SetActiveSession(&cfg, chosen); err != nil {
		return errors.New("could not record active profile: " + err.Error())
	}
	if err := config.Write(cfg); err != nil {
		return errors.New("could not save config: " + err.Error())
	}

	ui.Success("Switched to " + ui.StyleBold.Render(chosen))
	return nil
}
