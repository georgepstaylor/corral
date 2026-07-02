package cmd

import (
	"fmt"
	"strings"

	"github.com/georgetaylor/corral/internal/config"
	"github.com/georgetaylor/corral/internal/paths"
	"github.com/georgetaylor/corral/internal/ui"
	"github.com/georgetaylor/corral/internal/wrangler"
)

func cmdWhich() error {
	release, err := acquireLock()
	if err != nil {
		return err
	}
	defer release()

	cfg, err := config.Read()
	if err != nil {
		return err
	}

	result := wrangler.ResolveActive(&cfg, wrangler.VerifyFull)
	if result.Dirty {
		_ = config.Write(cfg)
	}

	if result.Drifted {
		fmt.Println(ui.StyleMuted.Render("Session has drifted from the last active profile (likely a direct `wrangler login`). Run `corral use <name>` to re-sync."))
		return nil
	}
	if result.Name == "" {
		fmt.Println(ui.StyleMuted.Render("No active profile — run `corral use` to switch to one."))
		return nil
	}

	active := result.Name
	meta := cfg.Profiles[active]
	lines := []string{ui.StyleBold.Render(active)}

	if meta.AccountID != "" {
		lines = append(lines, ui.StyleMuted.Render("account  ")+meta.AccountID)
	}

	lines = append(lines, ui.StyleMuted.Render("creds    ")+ui.StyleMuted.Render(paths.Profile(active)))

	fmt.Println("\n" + ui.StyleBox.Render(strings.Join(lines, "\n")) + "\n")
	return nil
}
