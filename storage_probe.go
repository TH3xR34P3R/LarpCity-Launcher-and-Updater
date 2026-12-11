package main

import (
	"errors"
	"fmt"
	"os"
	"syscall"
	"time"
)

func removeStorageProbe(name string, remove func(string) error, sleep func(time.Duration)) error {
	var e error
	for i := 0; i < 11; i++ {
		e = remove(name)
		if e == nil || errors.Is(e, os.ErrNotExist) {
			return nil
		}
		if !errors.Is(e, syscall.Errno(32)) && !errors.Is(e, syscall.Errno(33)) {
			break
		}
		if i < 10 {
			sleep(200 * time.Millisecond)
		}
	}
	return fmt.Errorf("Backup folder write probe could not be removed: %w. Close any process locking this file and retry. No alternate storage was used", e)
}
