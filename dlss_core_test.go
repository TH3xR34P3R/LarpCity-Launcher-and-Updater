package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCopyAndDigest(t *testing.T) {
	d := t.TempDir()
	a, b := filepath.Join(d, "a"), filepath.Join(d, "b")
	os.WriteFile(a, []byte("test"), 0600)
	if e := copyNew(a, b); e != nil {
		t.Fatal(e)
	}
	x, _ := digest(a)
	y, _ := digest(b)
	if x != y {
		t.Fatal("hash mismatch")
	}
	if copyNew(a, b) == nil {
		t.Fatal("overwrote backup")
	}
}
func TestRejectInvalid(t *testing.T) {
	d := t.TempDir()
	p := filepath.Join(d, names[0])
	os.WriteFile(p, []byte("not a dll"), 0600)
	if validDLL(p, names[0]) == nil {
		t.Fatal("accepted invalid DLL")
	}
	if e := validDLL(p, names[1]); e == nil || !strings.Contains(e.Error(), "filename") {
		t.Fatal(e)
	}
	if _, e := replace(d, d, p, "other.dll", nil, nil, nil); e == nil {
		t.Fatal("accepted arbitrary target")
	}
}
