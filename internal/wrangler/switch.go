package wrangler

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/georgetaylor/corral/internal/auth"
	"github.com/georgetaylor/corral/internal/config"
	"github.com/georgetaylor/corral/internal/fs"
	"github.com/georgetaylor/corral/internal/paths"
	"github.com/georgetaylor/corral/internal/ui"
)

// RunLogin runs the Cloudflare OAuth flow and writes credentials to default.toml.
func RunLogin(browser string) error {
	return auth.Login(browser)
}

// SnapshotWranglerConfig reads the current default.toml and returns a function
// that restores it to that state. If the file does not exist, restore is a no-op.
// Use this before calling RunLogin to allow rollback if subsequent validation fails.
func SnapshotWranglerConfig() func() error {
	p := paths.WranglerConfig()
	data, err := os.ReadFile(p)
	if err != nil {
		return func() error { return nil }
	}
	return func() error {
		if err := os.MkdirAll(filepath.Dir(p), 0700); err != nil {
			return err
		}
		return os.WriteFile(p, data, 0600)
	}
}

func SwitchProfile(name string, meta config.ProfileMeta, forceReauth bool) (config.ProfileMeta, error) {
	src := paths.Profile(name)
	if forceReauth {
		fmt.Println(ui.StyleMuted.Render("Forcing re-authentication for ") + ui.StyleBold.Render(name) + ui.StyleMuted.Render("…"))
		return reauthProfile(name, meta)
	}
	if _, err := os.Stat(src); os.IsNotExist(err) {
		fmt.Println(ui.StyleMuted.Render("No credentials for ") + ui.StyleBold.Render(name) + ui.StyleMuted.Render(" — launching Cloudflare login…"))
		return reauthProfile(name, meta)
	}
	if err := fs.CopyFile(src, paths.WranglerConfig()); err != nil {
		return meta, err
	}
	if CredentialsValid(meta) {
		// Validation may have refreshed/rotated the token in default.toml.
		// Persist it so the snapshot doesn't drift and a rotated refresh token
		// isn't lost.
		if err := fs.CopyFile(paths.WranglerConfig(), src); err != nil {
			fmt.Fprintln(os.Stderr, ui.StyleMuted.Render(
				"warning: could not update stored credentials for "+name+": "+err.Error()))
		}
		return meta, nil
	}
	fmt.Println(ui.StyleMuted.Render("Session expired for ") + ui.StyleBold.Render(name) + ui.StyleMuted.Render(" — re-launching Cloudflare login…"))
	return reauthProfile(name, meta)
}

func reauthProfile(name string, meta config.ProfileMeta) (config.ProfileMeta, error) {
	restore := SnapshotWranglerConfig()
	if err := RunLogin(meta.Browser); err != nil {
		return meta, fmt.Errorf("login failed: %w", err)
	}
	newID, err := ResolveAccountID()
	if err != nil {
		_ = restore()
		return meta, err
	}
	if meta.AccountID != "" && newID != "" && newID != meta.AccountID {
		_ = restore()
		return meta, fmt.Errorf(
			"re-authentication changed account (stored %s, got %s); to switch accounts, `corral rm %s` and `corral add` a new profile",
			meta.AccountID, newID, name,
		)
	}
	if newID != "" {
		meta.AccountID = newID
	}
	if err := os.MkdirAll(paths.ProfilesDir(), 0700); err != nil {
		return meta, err
	}
	if err := fs.CopyFile(paths.WranglerConfig(), paths.Profile(name)); err != nil {
		return meta, err
	}
	return meta, nil
}
