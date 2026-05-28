package lock

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/gofrs/flock"
)

func TestAcquire(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)

	release, err := Acquire()
	if err != nil {
		t.Fatalf("Acquire() error = %v", err)
	}
	defer release()

	lockPath := filepath.Join(dir, ".config", "corral", "corral.lock")
	if _, err := os.Stat(lockPath); err != nil {
		t.Fatalf("lock file not created: %v", err)
	}

	fl := flock.New(lockPath)
	ok, err := fl.TryLock()
	if err != nil {
		t.Fatalf("TryLock() error = %v", err)
	}
	if ok {
		t.Fatal("expected second TryLock to fail while lock is held")
	}
	_ = fl.Unlock()

	release()

	ok, err = fl.TryLock()
	if err != nil {
		t.Fatalf("TryLock() after release error = %v", err)
	}
	if !ok {
		t.Fatal("expected TryLock to succeed after release")
	}
	_ = fl.Unlock()
}

func TestAcquireBusy(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)

	release, err := Acquire()
	if err != nil {
		t.Fatalf("Acquire() error = %v", err)
	}
	defer release()

	_, err = Acquire()
	if !errors.Is(err, ErrBusy) {
		t.Fatalf("Acquire() while held = %v, want ErrBusy", err)
	}
}
