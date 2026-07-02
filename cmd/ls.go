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

func cmdLs() error {
	release, err := acquireLock()
	if err != nil {
		return err
	}
	defer release()

	cfg, err := config.Read()
	if err != nil {
		return err
	}

	if len(cfg.Profiles) == 0 {
		fmt.Println(ui.StyleMuted.Render("No profiles yet — run") + " " + ui.StyleAccent.Render("corral add") + ui.StyleMuted.Render(" to create one."))
		return nil
	}

	result := wrangler.ResolveActive(&cfg, wrangler.VerifyFull)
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
	return nil
}

func lsTags(name string, meta config.ProfileMeta, active string) []string {
	tags := []string{}
	if name == active {
		tags = append(tags, ui.StyleMuted.Render("active"))
	}
	if meta.AccountID != "" {
		tags = append(tags, ui.StyleMuted.Render("account: "+meta.AccountID))
	}
	if _, err := os.Stat(paths.Profile(name)); os.IsNotExist(err) {
		tags = append(tags, ui.StyleMuted.Render("no credentials"))
	}
	return tags
}
