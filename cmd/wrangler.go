package cmd

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

func wranglerCmd() (string, []string) {
	local := filepath.Join("node_modules", ".bin", "wrangler")
	if _, err := os.Stat(local); err == nil {
		return local, nil
	}
	return "bunx", []string{"wrangler"}
}

func runWranglerLogin(browser string) error {
	bin, args := wranglerCmd()
	cmd := exec.Command(bin, append(args, "login")...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr

	if browser != "" && runtime.GOOS == "darwin" {
		// On macOS, wrangler opens URLs via the npm `open` package which calls the
		// system `open` binary — it ignores BROWSER entirely. We inject a fake `open`
		// script early in PATH that forwards to `open -a <browser>`, intercepting the
		// call before the real /usr/bin/open is found.
		dir, cleanup, err := makeBrowserShim(browser)
		if err == nil {
			defer cleanup()
			cmd.Env = append(os.Environ(), "PATH="+dir+":"+os.Getenv("PATH"))
		}
	}

	return cmd.Run()
}

func makeBrowserShim(browser string) (dir string, cleanup func(), err error) {
	dir, err = os.MkdirTemp("", "wr-browser-*")
	if err != nil {
		return "", nil, err
	}
	script := filepath.Join(dir, "open")
	content := fmt.Sprintf("#!/bin/sh\n/usr/bin/open -a %q \"$@\"\n", browser)
	if err := os.WriteFile(script, []byte(content), 0755); err != nil {
		os.RemoveAll(dir)
		return "", nil, err
	}
	return dir, func() { os.RemoveAll(dir) }, nil
}

func activeProfile(cfg Config) string {
	current, err := os.ReadFile(wranglerConfigPath())
	if err != nil {
		return ""
	}
	current = bytes.TrimSpace(current)
	for name := range cfg.Profiles {
		stored, err := os.ReadFile(profilePath(name))
		if err != nil {
			continue
		}
		if bytes.Equal(current, bytes.TrimSpace(stored)) {
			return name
		}
	}
	return ""
}

func switchProfile(name string, meta ProfileMeta) error {
	src := profilePath(name)
	if _, err := os.Stat(src); os.IsNotExist(err) {
		fmt.Println(styleMuted.Render("No credentials for ") + styleBold.Render(name) + styleMuted.Render(" — launching wrangler login…"))
		if err := runWranglerLogin(meta.Browser); err != nil {
			return fmt.Errorf("wrangler login failed: %w", err)
		}
		if err := os.MkdirAll(profilesDir(), 0700); err != nil {
			return err
		}
		return copyFile(wranglerConfigPath(), src)
	}
	return copyFile(src, wranglerConfigPath())
}

type Account struct {
	Name string
	ID   string
}

func fetchAccounts() []Account {
	bin, args := wranglerCmd()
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

func copyFile(src, dst string) error {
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
