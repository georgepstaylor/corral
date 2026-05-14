package cmd

import (
	"fmt"
	"os"
	"strings"
)

func cmdLs() {
	cfg, err := readConfig()
	if err != nil {
		fail(err.Error())
		os.Exit(1)
	}

	if len(cfg.Profiles) == 0 {
		fmt.Println(styleMuted.Render("No profiles yet — run") + " " + styleAccent.Render("wr add") + styleMuted.Render(" to create one."))
		return
	}

	active := activeProfile(cfg)
	var sb strings.Builder
	sb.WriteString("\n")

	for _, name := range sortedProfileNames(cfg) {
		meta := cfg.Profiles[name]
		if name == active {
			sb.WriteString("  " + styleAccent.Render("●") + "  " + styleBold.Render(name))
		} else {
			sb.WriteString("  " + styleMuted.Render("○") + "  " + name)
		}
		sb.WriteString("  " + strings.Join(lsTags(name, meta, active), "  "))
		sb.WriteString("\n")
	}

	fmt.Println(sb.String())
}

func lsTags(name string, meta ProfileMeta, active string) []string {
	tags := []string{}
	if name == active {
		tags = append(tags, styleMuted.Render("active"))
	}
	if meta.AccountID != "" {
		id := meta.AccountID
		if len(id) > 8 {
			id = id[:8] + "…"
		}
		tags = append(tags, styleMuted.Render("account: "+id))
	}
	if _, err := os.Stat(profilePath(name)); os.IsNotExist(err) {
		tags = append(tags, styleMuted.Render("no credentials"))
	}
	return tags
}
