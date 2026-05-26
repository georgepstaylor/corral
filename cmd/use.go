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

	chosen, quit := ui.RunPicker(cfg, wrangler.ActiveProfile(cfg), query)
	if quit || chosen == "" {
		return
	}

	original := cfg.Profiles[chosen]
	meta := original
	if browser != "" {
		meta.Browser = browser
	}

	updated, err := wrangler.SwitchProfile(chosen, meta, reauth)
	if err != nil {
		ui.Fail(err.Error())
		os.Exit(1)
	}

	if updated != original {
		cfg.Profiles[chosen] = updated
		if err := config.Write(cfg); err != nil {
			ui.Fail("could not save config: " + err.Error())
			os.Exit(1)
		}
	}

	ui.Success("Switched to " + ui.StyleBold.Render(chosen))
}
