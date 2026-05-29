package wrangler

import (
	"fmt"

	"github.com/charmbracelet/huh"
	"github.com/georgetaylor/corral/internal/auth"
	"github.com/georgetaylor/corral/internal/config"
	"github.com/georgetaylor/corral/internal/ui"
)

type Account struct {
	Name string
	ID   string
}

func FetchAccounts() []Account {
	list, err := auth.ListAccounts()
	if err != nil {
		return nil
	}
	accounts := make([]Account, 0, len(list))
	for _, a := range list {
		accounts = append(accounts, Account{Name: a.Name, ID: a.ID})
	}
	return accounts
}

// fetchAccountsWithSpinner lists the current session's accounts while showing a spinner.
func fetchAccountsWithSpinner() []Account {
	var accounts []Account
	ui.RunWithSpinner("Checking Cloudflare session…", func() {
		accounts = FetchAccounts()
	})
	return accounts
}

func sessionMatchesAccounts(meta config.ProfileMeta, accounts []Account) bool {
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

func CredentialsValid(meta config.ProfileMeta) bool {
	return sessionMatchesAccounts(meta, fetchAccountsWithSpinner())
}

// ResolveAccountID returns the Cloudflare account ID to associate with the
// current login. An empty string with nil error means the user dismissed the
// selection or no accounts were returned; a non-nil error means the form
// itself failed (e.g. no TTY).
func ResolveAccountID() (string, error) {
	accounts := FetchAccounts()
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
