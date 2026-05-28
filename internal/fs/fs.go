package fs

import (
	"io"
	"os"
	"path/filepath"
)

const (
	privateFileMode = 0600
	privateDirMode  = 0700
)

// WriteFile atomically writes data to path by creating a temp file in the
// same directory and renaming over the destination. A crash mid-write leaves
// either the previous file intact or the temp file orphaned, never a truncated
// destination.
func WriteFile(path string, data []byte) error {
	return writeAtomic(path, func(f *os.File) error {
		_, err := f.Write(data)
		return err
	})
}

// CopyFile atomically copies src to dst using the same temp-and-rename pattern
// as WriteFile.
func CopyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	return writeAtomic(dst, func(f *os.File) error {
		_, err := io.Copy(f, in)
		return err
	})
}

func writeAtomic(path string, write func(*os.File) error) error {
	if err := os.MkdirAll(filepath.Dir(path), privateDirMode); err != nil {
		return err
	}

	dir := filepath.Dir(path)
	base := filepath.Base(path)
	f, err := os.CreateTemp(dir, base+".*.tmp")
	if err != nil {
		return err
	}
	tmpName := f.Name()
	defer os.Remove(tmpName)

	if err := write(f); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Chmod(privateFileMode); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(tmpName, path)
}
