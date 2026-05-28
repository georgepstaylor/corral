package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/charmbracelet/huh"
	"github.com/georgetaylor/corral/internal/config"
	"github.com/georgetaylor/corral/internal/fs"
	"github.com/georgetaylor/corral/internal/paths"
	"github.com/georgetaylor/corral/internal/ui"
	"github.com/georgetaylor/corral/internal/wrangler"
)

func cmdAdd(browser string, browserProvided bool) {
	defer acquireLock()()

	cfg, err := config.Read()
	if err != nil {
		ui.Fail(err.Error())
		os.Exit(1)
	}

	name, ok := promptProfileName(cfg)
	if !ok {
		return
	}

	restore := wrangler.SnapshotWranglerConfig()

	fmt.Println(ui.StyleMuted.Render("Launching Cloudflare login…"))
	if err := wrangler.RunLogin(browser); err != nil {
		ui.Fail("login failed: " + err.Error())
		os.Exit(1)
	}

	accountID, err := wrangler.ResolveAccountID()
	if err != nil {
		_ = restore()
		ui.Fail(err.Error())
		os.Exit(1)
	}

	existing, profileExists := cfg.Profiles[name]
	if profileExists && existing.AccountID != "" {
		if accountID == "" {
			_ = restore()
			ui.Fail("could not verify the Cloudflare account after login (no accounts returned). Your previous session has been restored.")
			os.Exit(1)
		}
		if accountID != existing.AccountID {
			_ = restore()
			ui.Fail(fmt.Sprintf(
				"re-authentication would change the account for profile %q (stored %s, current login %s). Your previous session has been restored. Use another profile name, or run %s and add again.",
				name, existing.AccountID, accountID, ui.StyleAccent.Render("corral rm "+name),
			))
			os.Exit(1)
		}
	}

	// One account maps to one profile. If this login resolves to an account
	// already claimed by a different profile, refuse rather than create a
	// duplicate that would be indistinguishable in the picker.
	if owner := config.ProfileForAccount(cfg, accountID, name); owner != "" {
		_ = restore()
		ui.Fail(fmt.Sprintf(
			"account %s is already saved as profile %s. Your previous session has been restored. Switch to it with %s, or remove it first with %s.",
			accountID, ui.StyleBold.Render(owner),
			ui.StyleAccent.Render("corral use "+owner), ui.StyleAccent.Render("corral rm "+owner),
		))
		os.Exit(1)
	}

	if err := saveCredentials(name); err != nil {
		ui.Fail(err.Error())
		os.Exit(1)
	}

	meta := config.ProfileMeta{}
	if profileExists {
		meta = existing
	}
	meta.AccountID = accountID
	if browserProvided {
		meta.Browser = browser
	}
	cfg.Profiles[name] = meta

	if err := wrangler.SetActiveSession(&cfg, name); err != nil {
		ui.Fail("could not record active profile: " + err.Error())
		os.Exit(1)
	}
	if err := config.Write(cfg); err != nil {
		ui.Fail("could not save config: " + err.Error())
		os.Exit(1)
	}

	ui.Success("Profile " + ui.StyleBold.Render(name) + " saved")
}

func promptProfileName(cfg config.Config) (string, bool) {
	var name string
	nameInput := huh.NewInput().
		Title("Profile name").
		Value(&name).
		Validate(func(s string) error {
			return config.ValidateProfileName(s)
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

func saveCredentials(name string) error {
	if err := os.MkdirAll(paths.ProfilesDir(), 0700); err != nil {
		return fmt.Errorf("could not create profiles dir: %w", err)
	}
	if err := fs.CopyFile(paths.WranglerConfig(), paths.Profile(name)); err != nil {
		return fmt.Errorf("could not save credentials: %w", err)
	}
	return nil
}
