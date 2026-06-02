package wrangler

import (
	"errors"
	"os"
	"testing"
	"time"

	"github.com/georgetaylor/corral/internal/auth"
	"github.com/georgetaylor/corral/internal/config"
	"github.com/georgetaylor/corral/internal/paths"
)

func future() string { return time.Now().UTC().Add(time.Hour).Format(time.RFC3339Nano) }

// stubLogin replaces the OAuth seam for one test.
func stubLogin(t *testing.T, fn func(string) (auth.Config, error)) {
	t.Helper()
	prev := login
	login = fn
	t.Cleanup(func() { login = prev })
}

// stubAccountsForConfig replaces the in-memory account-listing seam for one test.
func stubAccountsForConfig(t *testing.T, accounts []auth.Account, err error) {
	t.Helper()
	prev := accountsForConfig
	accountsForConfig = func(auth.Config) ([]auth.Account, error) { return accounts, err }
	t.Cleanup(func() { accountsForConfig = prev })
}

func TestInstallCredentials(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	creds := auth.Config{
		OAuthToken:     "tok",
		RefreshToken:   "ref",
		ExpirationTime: future(),
		Scopes:         []string{"account:read"},
	}
	if err := InstallCredentials("work", creds); err != nil {
		t.Fatal(err)
	}

	for _, p := range []string{paths.Profile("work"), paths.WranglerConfig()} {
		info, err := os.Stat(p)
		if err != nil {
			t.Fatalf("stat %s: %v", p, err)
		}
		if info.Mode().Perm() != 0o600 {
			t.Errorf("%s mode = %v; want 0600", p, info.Mode().Perm())
		}
		got, err := auth.LoadFromPath(p)
		if err != nil {
			t.Fatalf("load %s: %v", p, err)
		}
		if got.OAuthToken != "tok" || got.RefreshToken != "ref" {
			t.Errorf("%s creds = %+v", p, got)
		}
	}
}

// A profile with a still-valid session switches without triggering OAuth.
func TestPrepareSwitchValidProfileSkipsOAuth(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	if err := os.MkdirAll(paths.ProfilesDir(), 0o700); err != nil {
		t.Fatal(err)
	}
	stored := auth.Config{
		OAuthToken:     "tok",
		RefreshToken:   "ref",
		ExpirationTime: future(),
		Scopes:         []string{"account:read"},
	}
	if err := auth.SaveToPath(paths.Profile("work"), stored); err != nil {
		t.Fatal(err)
	}
	stubAccountsForConfig(t, []auth.Account{{ID: "acc1"}}, nil)
	stubLogin(t, func(string) (auth.Config, error) {
		t.Fatal("OAuth must not run for a profile with a valid session")
		return auth.Config{}, nil
	})

	creds, meta, err := PrepareSwitch("work", config.ProfileMeta{AccountID: "acc1"}, false)
	if err != nil {
		t.Fatal(err)
	}
	if creds.OAuthToken != "tok" {
		t.Errorf("creds = %+v", creds)
	}
	if meta.AccountID != "acc1" {
		t.Errorf("meta = %+v", meta)
	}
}

// Re-auth that resolves to a different account than the profile records is
// rejected, and nothing is written.
func TestPrepareSwitchReauthAccountMismatch(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	stubLogin(t, func(string) (auth.Config, error) {
		return auth.Config{OAuthToken: "new", RefreshToken: "r", ExpirationTime: future()}, nil
	})
	stubAccountsForConfig(t, []auth.Account{{ID: "different"}}, nil)

	_, _, err := PrepareSwitch("work", config.ProfileMeta{AccountID: "acc1"}, true)
	if err == nil {
		t.Fatal("expected an account-mismatch error")
	}
	if _, statErr := os.Stat(paths.Profile("work")); !os.IsNotExist(statErr) {
		t.Error("PrepareSwitch must not write the profile snapshot on mismatch")
	}
}

// A forced re-auth on a profile with no recorded account adopts the new account.
func TestPrepareSwitchReauthAdoptsAccount(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	stubLogin(t, func(string) (auth.Config, error) {
		return auth.Config{OAuthToken: "new", RefreshToken: "r", ExpirationTime: future()}, nil
	})
	stubAccountsForConfig(t, []auth.Account{{ID: "acc9", Name: "Acme"}}, nil)

	creds, meta, err := PrepareSwitch("fresh", config.ProfileMeta{}, true)
	if err != nil {
		t.Fatal(err)
	}
	if creds.OAuthToken != "new" {
		t.Errorf("creds = %+v", creds)
	}
	if meta.AccountID != "acc9" {
		t.Errorf("meta.AccountID = %q; want acc9", meta.AccountID)
	}
}

// A login failure surfaces as an error with no writes.
func TestPrepareSwitchLoginError(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	stubLogin(t, func(string) (auth.Config, error) {
		return auth.Config{}, errors.New("boom")
	})

	_, _, err := PrepareSwitch("work", config.ProfileMeta{}, true)
	if err == nil {
		t.Fatal("expected a login error")
	}
	if _, statErr := os.Stat(paths.Profile("work")); !os.IsNotExist(statErr) {
		t.Error("PrepareSwitch must not write on login failure")
	}
}
