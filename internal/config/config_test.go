package config

import (
	"testing"
)

func TestValidateProfileName(t *testing.T) {
	valid := []string{
		"work",
		"my-profile",
		"v2",
		"personal",
		"prod.cf",
		"acme_corp",
		"A1-x.y_z",
	}
	for _, name := range valid {
		if err := ValidateProfileName(name); err != nil {
			t.Errorf("ValidateProfileName(%q) = %v; want nil", name, err)
		}
	}

	invalid := []struct {
		name string
		desc string
	}{
		{"", "empty"},
		{"  ", "whitespace only"},
		{".", "dot"},
		{"..", "double-dot"},
		{"../x", "path traversal with slash"},
		{"a/b", "forward slash"},
		{"a\\b", "backslash"},
		{"hello world", "space"},
		{"héllo", "non-ASCII"},
		{"foo$bar", "dollar sign"},
		{"foo`bar", "backtick"},
		{"foo\x00bar", "null byte"},
	}
	for _, tc := range invalid {
		if err := ValidateProfileName(tc.name); err == nil {
			t.Errorf("ValidateProfileName(%q) = nil; want error (%s)", tc.name, tc.desc)
		}
	}
}

func TestSanitizeProfiles(t *testing.T) {
	cfg := Config{
		Profiles: map[string]ProfileMeta{
			"good":    {AccountID: "abc"},
			"../evil": {AccountID: "bad"},
			"a/b":     {AccountID: "bad2"},
		},
	}
	out := sanitizeProfiles(cfg)
	if _, ok := out.Profiles["good"]; !ok {
		t.Error("sanitizeProfiles dropped valid profile \"good\"")
	}
	if _, ok := out.Profiles["../evil"]; ok {
		t.Error("sanitizeProfiles kept traversal key \"../evil\"")
	}
	if _, ok := out.Profiles["a/b"]; ok {
		t.Error("sanitizeProfiles kept slash key \"a/b\"")
	}
}

func TestSanitizeActive(t *testing.T) {
	cfg := Config{
		Active:      "gone",
		Fingerprint: "abc123",
		Profiles: map[string]ProfileMeta{
			"good": {AccountID: "acc"},
		},
	}
	out := sanitizeActive(cfg)
	if out.Active != "" || out.Fingerprint != "" {
		t.Fatalf("sanitizeActive should clear session for missing profile, got active=%q fingerprint=%q", out.Active, out.Fingerprint)
	}
}
