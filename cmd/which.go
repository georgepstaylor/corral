package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/georgetaylor/corral/internal/config"
	"github.com/georgetaylor/corral/internal/paths"
	"github.com/georgetaylor/corral/internal/ui"
	"github.com/georgetaylor/corral/internal/wrangler"
)

func cmdWhich() {
	defer acquireLock()()

	cfg, err := config.Read()
	if err != nil {
		ui.Fail(err.Error())
		os.Exit(1)
	}

	result := wrangler.ResolveActive(&cfg, true)
	if result.Dirty {
		_ = config.Write(cfg)
	}

	if result.Drifted {
		fmt.Println(ui.StyleMuted.Render("Session has drifted from the last active profile (likely a direct `wrangler login`). Run `corral use <name>` to re-sync."))
		return
	}
	if result.Name == "" {
		fmt.Println(ui.StyleMuted.Render("No active profile — run `corral use` to switch to one."))
		return
	}

	active := result.Name
	meta := cfg.Profiles[active]
	lines := []string{ui.StyleBold.Render(active)}

	if meta.AccountID != "" {
		id := meta.AccountID
		if len(id) > 12 {
			id = id[:12] + "…"
		}
		lines = append(lines, ui.StyleMuted.Render("account  ")+id)
	}

	lines = append(lines, ui.StyleMuted.Render("creds    ")+ui.StyleMuted.Render(paths.Profile(active)))

	fmt.Println("\n" + ui.StyleBox.Render(strings.Join(lines, "\n")) + "\n")
}
