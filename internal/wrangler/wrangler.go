package wrangler

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/charmbracelet/huh"
	"github.com/georgetaylor/corral/internal/config"
	"github.com/georgetaylor/corral/internal/paths"
	"github.com/georgetaylor/corral/internal/ui"
)

const wranglerBinEnv = "CORRAL_WRANGLER_BIN"

// Cmd returns argv[0] and prefix args corral uses before forwarding wrangler subcommands.
func Cmd() (string, []string) {
	if p := strings.TrimSpace(os.Getenv(wranglerBinEnv)); p != "" {
		return p, nil
	}
	if local := findLocalBin(); local != "" {
		return local, nil
	}
	if p, err := exec.LookPath("wrangler"); err == nil {
		return p, nil
	}
	if _, err := exec.LookPath("npx"); err == nil {
		return "npx", []string{"wrangler"}
	}
	return "bunx", []string{"wrangler"}
}

func findLocalBin() string {
	dir, err := os.Getwd()
	if err != nil {
		return ""
	}
	names := []string{"wrangler"}
	if runtime.GOOS == "windows" {
		names = []string{"wrangler.cmd", "wrangler"}
	}
	for {
		base := filepath.Join(dir, "node_modules", ".bin")
		for _, name := range names {
			p := filepath.Join(base, name)
			if fi, err := os.Stat(p); err == nil && !fi.IsDir() {
				return p
			}
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}
		dir = parent
	}
}

func RunLogin(browser string) error {
	bin, args := Cmd()
	cmd := exec.Command(bin, append(args, "login")...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr

	if browser != "" && runtime.GOOS == "darwin" {
		dir, cleanup, err := makeBrowserShim()
		if err == nil {
			defer cleanup()
			cmd.Env = append(os.Environ(),
				"PATH="+dir+":"+os.Getenv("PATH"),
				"WR_BROWSER="+browser,
			)
		}
	}

	return cmd.Run()
}

func makeBrowserShim() (dir string, cleanup func(), err error) {
	dir, err = os.MkdirTemp("", "corral-browser-*")
	if err != nil {
		return "", nil, err
	}
	script := filepath.Join(dir, "open")
	const content = "#!/bin/sh\nexec /usr/bin/open -a \"$WR_BROWSER\" \"$@\"\n"
	if err := os.WriteFile(script, []byte(content), 0755); err != nil {
		os.RemoveAll(dir)
		return "", nil, err
	}
	return dir, func() { os.RemoveAll(dir) }, nil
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

// ActiveResult is the resolved active profile and whether config should be saved.
type ActiveResult struct {
	Name    string
	Drifted bool
	Dirty   bool
}

// SetActiveSession records name as the active profile and fingerprints the live Wrangler config.
func SetActiveSession(cfg *config.Config, name string) error {
	fp, err := WranglerConfigFingerprint()
	if err != nil {
		return err
	}
	cfg.Active = name
	cfg.Fingerprint = fp
	return nil
}

// ClearActiveSession removes recorded active profile state.
func ClearActiveSession(cfg *config.Config) {
	cfg.Active = ""
	cfg.Fingerprint = ""
}

// ResolveActive returns the active profile. When verify is false (e.g. corral prompt),
// the stored active name is returned without calling wrangler whoami.
func ResolveActive(cfg *config.Config, verify bool) ActiveResult {
	if cfg.Active != "" {
		if _, ok := cfg.Profiles[cfg.Active]; !ok {
			ClearActiveSession(cfg)
			return ActiveResult{Dirty: true}
		}
		if !verify {
			return ActiveResult{Name: cfg.Active}
		}
		return resolveActiveVerified(cfg)
	}
	if !verify {
		return ActiveResult{}
	}
	name := matchProfileByCredentials(*cfg)
	if name == "" {
		return ActiveResult{}
	}
	if err := SetActiveSession(cfg, name); err != nil {
		return ActiveResult{}
	}
	return ActiveResult{Name: name, Dirty: true}
}

func resolveActiveVerified(cfg *config.Config) ActiveResult {
	name := cfg.Active
	data, err := os.ReadFile(paths.WranglerConfig())
	if err != nil {
		ClearActiveSession(cfg)
		return ActiveResult{Drifted: true, Dirty: true}
	}
	fp := fingerprintData(data)
	if fp == cfg.Fingerprint {
		return ActiveResult{Name: name}
	}

	meta := cfg.Profiles[name]
	var accounts []Account
	ui.RunWithSpinner("Checking Cloudflare session…", func() {
		accounts = FetchAccounts()
	})
	if sessionMatchesAccounts(meta, accounts) {
		cfg.Fingerprint = fp
		return ActiveResult{Name: name, Dirty: true}
	}

	ClearActiveSession(cfg)
	return ActiveResult{Drifted: true, Dirty: true}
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

func fingerprintData(data []byte) string {
	sum := sha256.Sum256(bytes.TrimSpace(data))
	return hex.EncodeToString(sum[:])
}

// WranglerConfigFingerprint returns a SHA-256 hex digest of the live Wrangler config file.
func WranglerConfigFingerprint() (string, error) {
	data, err := os.ReadFile(paths.WranglerConfig())
	if err != nil {
		return "", err
	}
	return fingerprintData(data), nil
}

func matchProfileByCredentials(cfg config.Config) string {
	current, err := os.ReadFile(paths.WranglerConfig())
	if err != nil {
		return ""
	}
	current = bytes.TrimSpace(current)
	for name := range cfg.Profiles {
		stored, err := os.ReadFile(paths.Profile(name))
		if err != nil {
			continue
		}
		if bytes.Equal(current, bytes.TrimSpace(stored)) {
			return name
		}
	}
	return ""
}

func SwitchProfile(name string, meta config.ProfileMeta, forceReauth bool) (config.ProfileMeta, error) {
	src := paths.Profile(name)
	if forceReauth {
		fmt.Println(ui.StyleMuted.Render("Forcing re-authentication for ") + ui.StyleBold.Render(name) + ui.StyleMuted.Render("…"))
		return reauthProfile(name, meta)
	}
	if _, err := os.Stat(src); os.IsNotExist(err) {
		fmt.Println(ui.StyleMuted.Render("No credentials for ") + ui.StyleBold.Render(name) + ui.StyleMuted.Render(" — launching wrangler login…"))
		return reauthProfile(name, meta)
	}
	if err := CopyFile(src, paths.WranglerConfig()); err != nil {
		return meta, err
	}
	if CredentialsValid(meta) {
		return meta, nil
	}
	fmt.Println(ui.StyleMuted.Render("Session expired for ") + ui.StyleBold.Render(name) + ui.StyleMuted.Render(" — re-launching wrangler login…"))
	return reauthProfile(name, meta)
}

func reauthProfile(name string, meta config.ProfileMeta) (config.ProfileMeta, error) {
	restore := SnapshotWranglerConfig()
	if err := RunLogin(meta.Browser); err != nil {
		return meta, fmt.Errorf("wrangler login failed: %w", err)
	}
	newID := ResolveAccountID()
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
	if err := CopyFile(paths.WranglerConfig(), paths.Profile(name)); err != nil {
		return meta, err
	}
	return meta, nil
}

func CredentialsValid(meta config.ProfileMeta) bool {
	var accounts []Account
	ui.RunWithSpinner("Checking Cloudflare session…", func() {
		accounts = FetchAccounts()
	})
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

type Account struct {
	Name string
	ID   string
}

func FetchAccounts() []Account {
	bin, args := Cmd()
	cmd := exec.Command(bin, append(args, "whoami", "--json")...)
	out, err := cmd.Output()
	if err != nil {
		return nil
	}

	var payload struct {
		Accounts []struct {
			Name string `json:"name"`
			ID   string `json:"id"`
		} `json:"accounts"`
	}
	if err := json.Unmarshal(out, &payload); err != nil {
		return nil
	}

	accounts := make([]Account, 0, len(payload.Accounts))
	for _, a := range payload.Accounts {
		if a.ID != "" {
			accounts = append(accounts, Account{Name: a.Name, ID: a.ID})
		}
	}
	return accounts
}

func ResolveAccountID() string {
	accounts := FetchAccounts()
	switch len(accounts) {
	case 0:
		return ""
	case 1:
		ui.Success("Account: " + ui.StyleBold.Render(accounts[0].Name))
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

func CopyFile(src, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0700); err != nil {
		return err
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	defer out.Close()
	_, err = io.Copy(out, in)
	return err
}
