package lock

import (
	"errors"
	"os"
	"path/filepath"

	"github.com/georgetaylor/corral/internal/paths"
	"github.com/gofrs/flock"
)

// ErrBusy means another corral instance holds the lock.
var ErrBusy = errors.New("another corral instance is running")

// Acquire takes an exclusive, non-blocking lock guarding all corral
// mutations. The returned release func must be called when done.
func Acquire() (release func(), err error) {
	if err := os.MkdirAll(paths.ConfigDir(), 0700); err != nil {
		return nil, err
	}
	fl := flock.New(filepath.Join(paths.ConfigDir(), "corral.lock"))
	ok, err := fl.TryLock()
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, ErrBusy
	}
	return func() { _ = fl.Unlock() }, nil
}
