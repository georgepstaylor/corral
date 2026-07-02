package cmd

import (
	"errors"
	"fmt"

	"github.com/georgetaylor/corral/internal/lock"
)

func acquireLock() (func(), error) {
	release, err := lock.Acquire()
	if err != nil {
		if errors.Is(err, lock.ErrBusy) {
			return nil, errors.New("another corral instance is running — try again in a moment")
		}
		return nil, fmt.Errorf("could not acquire lock: %w", err)
	}
	return release, nil
}
