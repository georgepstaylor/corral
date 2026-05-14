package cmd

import (
	"fmt"
	"os"
	"strings"
)

func cmdWhich() {
	cfg, err := readConfig()
	if err != nil {
		fail(err.Error())
		os.Exit(1)
	}

	active := activeProfile(cfg)
	if active == "" {
		fmt.Println(styleMuted.Render("No matching profile — wrangler may be using manually set credentials."))
		return
	}

	meta := cfg.Profiles[active]
	lines := []string{styleBold.Render(active)}

	if meta.AccountID != "" {
		id := meta.AccountID
		if len(id) > 12 {
			id = id[:12] + "…"
		}
		lines = append(lines, styleMuted.Render("account  ")+id)
	}

	lines = append(lines, styleMuted.Render("creds    ")+styleMuted.Render(profilePath(active)))

	fmt.Println("\n" + styleBox.Render(strings.Join(lines, "\n")) + "\n")
}
