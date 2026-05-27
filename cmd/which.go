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
	cfg, err := config.Read()
	if err != nil {
		ui.Fail(err.Error())
		os.Exit(1)
	}

	result := wrangler.ResolveActive(&cfg, true)
	if result.Dirty {
		_ = config.Write(cfg)
	}

	if result.Drifted || result.Name == "" {
		fmt.Println(ui.StyleMuted.Render("No matching profile — wrangler may be using manually set credentials."))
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
