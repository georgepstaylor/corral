package wrangler

import (
	"fmt"
	"os"

	"github.com/georgetaylor/corral/internal/auth"
	"github.com/georgetaylor/corral/internal/config"
	"github.com/georgetaylor/corral/internal/paths"
	"github.com/georgetaylor/corral/internal/ui"
)

// login is a seam so tests can stand in for the interactive OAuth flow.
var login = auth.Login

// RunLogin runs the Cloudflare OAuth flow and returns the obtained credentials
// in memory. It performs no file writes, so it can run without the corral lock.
func RunLogin(browser string) (auth.Config, error) {
	return login(browser)
}

// PrepareSwitch resolves the credentials to install when switching to name,
// performing OAuth and account verification as needed. It writes NO files, so
// the (possibly multi-minute) browser/network work runs without the corral
// lock; callers persist the result via InstallCredentials under the lock. The
// returned ProfileMeta carries any account-ID update discovered during login.
func PrepareSwitch(name string, meta config.ProfileMeta, forceReauth bool) (auth.Config, config.ProfileMeta, error) {
	src := paths.Profile(name)

	if forceReauth {
		fmt.Println(ui.StyleMuted.Render("Forcing re-authentication for ") + ui.StyleBold.Render(name) + ui.StyleMuted.Render("…"))
		return prepareReauth(name, meta)
	}
	if _, err := os.Stat(src); os.IsNotExist(err) {
		fmt.Println(ui.StyleMuted.Render("No credentials for ") + ui.StyleBold.Render(name) + ui.StyleMuted.Render(" — launching Cloudflare login…"))
		return prepareReauth(name, meta)
	}

	stored, err := auth.LoadFromPath(src)
	if err == nil {
		// Refresh in memory (rotated token, if any, is returned — InstallCredentials
		// persists it to both the profile and default.toml) and confirm the session
		// still resolves to the profile's account.
		if refreshed, rerr := auth.RefreshConfig(stored); rerr == nil {
			if accounts, aerr := accountsForConfig(refreshed); aerr == nil && sessionMatchesAccounts(meta, accounts) {
				return refreshed, meta, nil
			}
		}
	}

	fmt.Println(ui.StyleMuted.Render("Session expired for ") + ui.StyleBold.Render(name) + ui.StyleMuted.Render(" — re-launching Cloudflare login…"))
	return prepareReauth(name, meta)
}

// prepareReauth runs OAuth and returns the new credentials + updated meta
// without writing anything. Account drift (login resolved to a different
// account than the profile records) is rejected here, before any write.
func prepareReauth(name string, meta config.ProfileMeta) (auth.Config, config.ProfileMeta, error) {
	newCfg, err := RunLogin(meta.Browser)
	if err != nil {
		return auth.Config{}, meta, fmt.Errorf("login failed: %w", err)
	}
	newID, err := ResolveAccountID(newCfg)
	if err != nil {
		return auth.Config{}, meta, err
	}
	if meta.AccountID != "" && newID != "" && newID != meta.AccountID {
		return auth.Config{}, meta, fmt.Errorf(
			"re-authentication changed account (stored %s, got %s); to switch accounts, `corral rm %s` and `corral add` a new profile",
			meta.AccountID, newID, name,
		)
	}
	if newID != "" {
		meta.AccountID = newID
	}
	return newCfg, meta, nil
}

// InstallCredentials persists creds as profile name's snapshot and as the live
// Wrangler session (default.toml). It is the only writer in the switch flow and
// must be called under the corral lock.
func InstallCredentials(name string, creds auth.Config) error {
	if err := os.MkdirAll(paths.ProfilesDir(), 0700); err != nil {
		return err
	}
	if err := auth.SaveToPath(paths.Profile(name), creds); err != nil {
		return fmt.Errorf("could not save credentials: %w", err)
	}
	if err := auth.Save(creds); err != nil {
		return fmt.Errorf("could not write Wrangler session: %w", err)
	}
	return nil
}
