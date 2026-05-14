package cmd

import (
	"fmt"
	"os"
)

func cmdUse(args []string) {
	browser := parseFlag(args, "--browser")

	cfg, err := readConfig()
	if err != nil {
		fail(err.Error())
		os.Exit(1)
	}

	if len(cfg.Profiles) == 0 {
		fmt.Println(styleMuted.Render("No profiles yet — run") + " " + styleAccent.Render("wr add") + styleMuted.Render(" to create one."))
		return
	}

	var chosen string
	var quit bool
	if hasFlag(args, "--huh") {
		chosen, quit = runHuhPicker(cfg)
	} else {
		chosen, quit = runPicker(cfg)
	}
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
