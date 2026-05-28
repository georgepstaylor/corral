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

func cmdLs() {
	defer acquireLock()()

	cfg, err := config.Read()
	if err != nil {
		ui.Fail(err.Error())
		os.Exit(1)
	}

	if len(cfg.Profiles) == 0 {
		fmt.Println(ui.StyleMuted.Render("No profiles yet — run") + " " + ui.StyleAccent.Render("corral add") + ui.StyleMuted.Render(" to create one."))
		return
	}

	result := wrangler.ResolveActive(&cfg, true)
	if result.Dirty {
		_ = config.Write(cfg)
	}
	active := result.Name
	var sb strings.Builder
	sb.WriteString("\n")

	for _, name := range config.SortedNames(cfg) {
		meta := cfg.Profiles[name]
		if name == active {
			sb.WriteString("  " + ui.StyleAccent.Render("●") + "  " + ui.StyleBold.Render(name))
		} else {
			sb.WriteString("  " + ui.StyleMuted.Render("○") + "  " + name)
		}
		sb.WriteString("  " + strings.Join(lsTags(name, meta, active), "  "))
		sb.WriteString("\n")
	}

	fmt.Println(sb.String())
}

func lsTags(name string, meta config.ProfileMeta, active string) []string {
	tags := []string{}
	if name == active {
		tags = append(tags, ui.StyleMuted.Render("active"))
	}
	if meta.AccountID != "" {
		id := meta.AccountID
		if len(id) > 8 {
			id = id[:8] + "…"
		}
		tags = append(tags, ui.StyleMuted.Render("account: "+id))
	}
	if _, err := os.Stat(paths.Profile(name)); os.IsNotExist(err) {
		tags = append(tags, ui.StyleMuted.Render("no credentials"))
	}
	return tags
}
