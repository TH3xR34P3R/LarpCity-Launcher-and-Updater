package main

import (
	"os"
	"syscall"
	"testing"
	"time"
)

func TestStorageProbe(t *testing.T) {
	for _, tc := range []struct {
		err            error
		failures, want int
		ok             bool
	}{{syscall.Errno(32), 2, 3, true}, {syscall.Errno(33), 20, 11, false}, {os.ErrPermission, 20, 1, false}, {os.ErrNotExist, 20, 1, true}} {
		n := 0
		waits := 0
		e := removeStorageProbe("probe", func(string) error {
			n++
			if n <= tc.failures {
				return tc.err
			}
			return nil
		}, func(time.Duration) { waits++ })
		if n != tc.want || (e == nil) != tc.ok || waits != n-1 {
			t.Fatalf("%+v calls=%d waits=%d err=%v", tc, n, waits, e)
		}
	}
}
