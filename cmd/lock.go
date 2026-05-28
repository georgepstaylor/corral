package cmd

import (
	"errors"
	"os"

	"github.com/georgetaylor/corral/internal/lock"
	"github.com/georgetaylor/corral/internal/ui"
)

func acquireLock() func() {
	release, err := lock.Acquire()
	if err != nil {
		if errors.Is(err, lock.ErrBusy) {
			ui.Fail("another corral instance is running — try again in a moment")
		} else {
			ui.Fail("could not acquire lock: " + err.Error())
		}
		os.Exit(1)
	}
	return release
}
