package wrangler

import (
	"fmt"

	"github.com/charmbracelet/huh"
	"github.com/georgetaylor/corral/internal/auth"
	"github.com/georgetaylor/corral/internal/config"
	"github.com/georgetaylor/corral/internal/ui"
)

// fetchAccountsWithSpinner lists the current LIVE session's accounts (reading
// and refreshing default.toml) while showing a spinner. The error lets callers
// tell a failed request from a different account set.
func fetchAccountsWithSpinner() ([]auth.Account, error) {
	var (
		accounts []auth.Account
		err      error
	)
	ui.RunWithSpinner("Checking Cloudflare session…", func() {
		accounts, err = auth.ListAccounts()
	})
	return accounts, err
}

// fetchAccounts is a seam so tests can stub live-session account listing.
var fetchAccounts = fetchAccountsWithSpinner

// accountsForConfig lists accounts for in-memory credentials (post-login, before
// anything is written to disk) while showing a spinner. Seam for tests.
var accountsForConfig = func(cfg auth.Config) ([]auth.Account, error) {
	var (
		accounts []auth.Account
		err      error
	)
	ui.RunWithSpinner("Checking Cloudflare session…", func() {
		accounts, err = auth.ListAccountsForConfig(cfg)
	})
	return accounts, err
}

func sessionMatchesAccounts(meta config.ProfileMeta, accounts []auth.Account) bool {
	if len(accounts) == 0 {
		return false
	}
	if meta.AccountID == "" {
		return true
	}
	for _, a := range accounts {
		if a.ID == meta.AccountID {
			return true
		}
	}
	return false
}

// ResolveAccountID returns the Cloudflare account ID to associate with a login,
// using the in-memory credentials (no on-disk session needed). An empty string
// with nil error means the user dismissed the selection or the session has no
// accounts; a non-nil error means listing or the selector failed.
func ResolveAccountID(cfg auth.Config) (string, error) {
	accounts, err := accountsForConfig(cfg)
	if err != nil {
		return "", err
	}
	switch len(accounts) {
	case 0:
		return "", nil
	case 1:
		ui.Success("Account: " + ui.StyleBold.Render(accounts[0].Name))
		return accounts[0].ID, nil
	default:
		options := make([]huh.Option[string], len(accounts))
		for i, a := range accounts {
			options[i] = huh.NewOption(a.Name, a.ID)
		}
		var chosen string
		if err := huh.NewForm(huh.NewGroup(
			huh.NewSelect[string]().
				Title("Select account").
				Options(options...).
				Value(&chosen),
		)).Run(); err != nil {
			return "", fmt.Errorf("could not show account selector: %w", err)
		}
		return chosen, nil
	}
}
