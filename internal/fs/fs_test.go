package fs

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestWriteFileCreatesDirAndContent(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "nested", "creds.toml")

	want := []byte("oauth_token = \"abc\"\n")
	if err := WriteFile(path, want); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	if string(got) != string(want) {
		t.Fatalf("content = %q; want %q", got, want)
	}
	assertPrivateFileMode(t, path)
}

func TestWriteFileOverwrites(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "creds.toml")

	if err := WriteFile(path, []byte("old")); err != nil {
		t.Fatalf("WriteFile (old): %v", err)
	}
	if err := WriteFile(path, []byte("new")); err != nil {
		t.Fatalf("WriteFile (new): %v", err)
	}

	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	if string(got) != "new" {
		t.Fatalf("content = %q; want %q", got, "new")
	}
}

func TestCopyFileContentAndMode(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "src.toml")
	dst := filepath.Join(dir, "out", "dst.toml")

	want := []byte("refresh_token = \"xyz\"\n")
	if err := os.WriteFile(src, want, 0644); err != nil {
		t.Fatalf("seed src: %v", err)
	}

	if err := CopyFile(src, dst); err != nil {
		t.Fatalf("CopyFile: %v", err)
	}

	got, err := os.ReadFile(dst)
	if err != nil {
		t.Fatalf("ReadFile dst: %v", err)
	}
	if string(got) != string(want) {
		t.Fatalf("content = %q; want %q", got, want)
	}
	// Destination is forced to private mode regardless of the source's mode.
	assertPrivateFileMode(t, dst)
}

func TestCopyFileMissingSource(t *testing.T) {
	dir := t.TempDir()
	if err := CopyFile(filepath.Join(dir, "nope.toml"), filepath.Join(dir, "dst.toml")); err == nil {
		t.Fatal("expected error copying a missing source file")
	}
}

func assertPrivateFileMode(t *testing.T, path string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		return // Unix permission bits aren't meaningful on Windows.
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("Stat: %v", err)
	}
	if perm := info.Mode().Perm(); perm != privateFileMode {
		t.Fatalf("mode = %o; want %o", perm, privateFileMode)
	}
}
