package cmd

import (
	"fmt"
	"os"
	"regexp"
	"strings"

	"github.com/charmbracelet/huh"
)

var validProfileName = regexp.MustCompile(`^[A-Za-z0-9._-]+$`)

func cmdAdd(args []string) {
	browser, browserProvided := parseFlagExplicit(args, "--browser")

	cfg, err := readConfig()
	if err != nil {
		fail(err.Error())
		os.Exit(1)
	}

	name, ok := promptProfileName(cfg)
	if !ok {
		return
	}

	fmt.Println(styleMuted.Render("Launching wrangler login…"))
	if err := runWranglerLogin(browser); err != nil {
		fail("wrangler login failed: " + err.Error())
		os.Exit(1)
	}

	accountID := resolveAccountID()

	existing, profileExists := cfg.Profiles[name]
	if profileExists && existing.AccountID != "" {
		if accountID == "" {
			fail("could not verify the Cloudflare account after login (wrangler whoami returned no accounts). Your wrangler session may still have updated; profile files were not changed.")
			os.Exit(1)
		}
		if accountID != existing.AccountID {
			fail(fmt.Sprintf(
				"re-authentication would change the account for profile %q (stored %s, current login %s). Use another profile name, or run %s and add again.",
				name, existing.AccountID, accountID, styleAccent.Render("wr rm "+name),
			))
			os.Exit(1)
		}
	}

	if err := saveCredentials(name); err != nil {
		fail(err.Error())
		os.Exit(1)
	}

	meta := ProfileMeta{}
	if profileExists {
		meta = existing
	}
	meta.AccountID = accountID
	if browserProvided {
		meta.Browser = browser
	}
	cfg.Profiles[name] = meta

	if err := writeConfig(cfg); err != nil {
		fail("could not save config: " + err.Error())
		os.Exit(1)
	}

	success("Profile " + styleBold.Render(name) + " saved")
}

func parseFlag(args []string, flag string) string {
	v, _ := parseFlagExplicit(args, flag)
	return v
}

// parseFlagExplicit reports whether flag appears in args. If it does, value is
// the following token or "" when absent (e.g. --browser at end of argv).
func parseFlagExplicit(args []string, flag string) (value string, provided bool) {
	for i, arg := range args {
		if arg != flag {
			continue
		}
		provided = true
		if i+1 < len(args) {
			value = args[i+1]
		}
		return value, true
	}
	return "", false
}

func hasFlag(args []string, flag string) bool {
	for _, arg := range args {
		if arg == flag {
			return true
		}
	}
	return false
}

func promptProfileName(cfg Config) (string, bool) {
	var name string
	nameInput := huh.NewInput().
		Title("Profile name").
		Value(&name).
		Validate(func(s string) error {
			s = strings.TrimSpace(s)
			if s == "" {
				return fmt.Errorf("name cannot be empty")
			}
			if !validProfileName.MatchString(s) {
				return fmt.Errorf("name must contain only letters, numbers, dots, hyphens, and underscores")
			}
			return nil
		})

	if err := huh.NewForm(huh.NewGroup(nameInput)).Run(); err != nil {
		return "", false
	}
	name = strings.TrimSpace(name)

	if _, exists := cfg.Profiles[name]; exists {
		var reauth bool
		confirm := huh.NewConfirm().
			Title(fmt.Sprintf("%q already exists. Re-authenticate?", name)).
			Value(&reauth)
		if err := huh.NewForm(huh.NewGroup(confirm)).Run(); err != nil || !reauth {
			return "", false
		}
	}

	return name, true
}

func resolveAccountID() string {
	accounts := fetchAccounts()
	switch len(accounts) {
	case 0:
		return ""
	case 1:
		success("Account: " + styleBold.Render(accounts[0].Name))
		return accounts[0].ID
	default:
		options := make([]huh.Option[string], len(accounts))
		for i, a := range accounts {
			options[i] = huh.NewOption(a.Name, a.ID)
		}
		var chosen string
		huh.NewForm(huh.NewGroup( //nolint
			huh.NewSelect[string]().
				Title("Select account").
				Options(options...).
				Value(&chosen),
		)).Run()
		return chosen
	}
}

func saveCredentials(name string) error {
	if err := os.MkdirAll(profilesDir(), 0700); err != nil {
		return fmt.Errorf("could not create profiles dir: %w", err)
	}
	if err := copyFile(wranglerConfigPath(), profilePath(name)); err != nil {
		return fmt.Errorf("could not save credentials: %w", err)
	}
	return nil
}
