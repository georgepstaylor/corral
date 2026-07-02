package cmd

import (
	"errors"
	"fmt"
	"strings"

	"github.com/charmbracelet/huh"
	"github.com/georgetaylor/corral/internal/config"
	"github.com/georgetaylor/corral/internal/ui"
	"github.com/georgetaylor/corral/internal/wrangler"
)

func cmdAdd(browser string, browserProvided bool) error {
	cfg, err := config.Read()
	if err != nil {
		return err
	}

	name, ok := promptProfileName(cfg)
	if !ok {
		return nil
	}

	// Login + account selection run unlocked. RunLogin returns the credentials
	// in memory and writes nothing, so nothing needs restoring on failure.
	fmt.Println(ui.StyleMuted.Render("Launching Cloudflare login…"))
	creds, err := wrangler.RunLogin(browser)
	if err != nil {
		return errors.New("login failed: " + err.Error())
	}

	accountID, err := wrangler.ResolveAccountID(creds)
	if err != nil {
		return err
	}
	// A profile must map to an account; ResolveAccountID returns "" only when the
	// session genuinely lists zero accounts (cancellation/network errors surface
	// above). Reject rather than save an unbindable profile.
	if accountID == "" {
		return errors.New("this Cloudflare login has no accounts; a profile must map to an account, so nothing was saved")
	}

	// Commit: take the exclusive lock only for the writes, re-reading config so
	// conflict checks run against current state.
	release, err := acquireLock()
	if err != nil {
		return err
	}
	defer release()

	cfg, err = config.Read()
	if err != nil {
		return err
	}

	existing, profileExists := cfg.Profiles[name]
	if profileExists && existing.AccountID != "" && accountID != existing.AccountID {
		return fmt.Errorf(
			"re-authentication would change the account for profile %q (stored %s, current login %s). Use another profile name, or run %s and add again.",
			name, existing.AccountID, accountID, ui.StyleAccent.Render("corral rm "+name),
		)
	}

	// One account maps to one profile. If this login resolves to an account
	// already claimed by a different profile, refuse rather than create a
	// duplicate that would be indistinguishable in the picker.
	if owner := config.ProfileForAccount(cfg, accountID, name); owner != "" {
		return fmt.Errorf(
			"account %s is already saved as profile %s. Switch to it with %s, or remove it first with %s.",
			accountID, ui.StyleBold.Render(owner),
			ui.StyleAccent.Render("corral use "+owner), ui.StyleAccent.Render("corral rm "+owner),
		)
	}

	if err := wrangler.InstallCredentials(name, creds); err != nil {
		return err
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
		return errors.New("could not record active profile: " + err.Error())
	}
	if err := config.Write(cfg); err != nil {
		return errors.New("could not save config: " + err.Error())
	}

	ui.Success("Profile " + ui.StyleBold.Render(name) + " saved")
	return nil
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
