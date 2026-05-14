package cmd

import (
	"fmt"
	"os"
)

func cmdUse(args []string) {
	browser := parseFlag(args, "--browser")
	query := firstPositional(args)

	cfg, err := readConfig()
	if err != nil {
		fail(err.Error())
		os.Exit(1)
	}

	if len(cfg.Profiles) == 0 {
		fmt.Println(styleMuted.Render("No profiles yet — run") + " " + styleAccent.Render("wr add") + styleMuted.Render(" to create one."))
		return
	}

	chosen, quit := runPicker(cfg, query)
	if quit || chosen == "" {
		return
	}

	meta := cfg.Profiles[chosen]
	if browser != "" {
		meta.Browser = browser
	}

	if err := switchProfile(chosen, meta); err != nil {
		fail(err.Error())
		os.Exit(1)
	}
	success("Switched to " + styleBold.Render(chosen))
}

// firstPositional returns the first non-flag arg (skipping flags + their values).
func firstPositional(args []string) string {
	skipNext := false
	for _, a := range args {
		if skipNext {
			skipNext = false
			continue
		}
		if len(a) > 0 && a[0] == '-' {
			// known value-taking flags so we skip the value too
			switch a {
			case "--browser":
				skipNext = true
			}
			continue
		}
		return a
	}
	return ""
}
