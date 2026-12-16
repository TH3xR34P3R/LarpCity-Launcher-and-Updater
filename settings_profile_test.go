package main

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestSettingsCandidates(t *testing.T) {
	root := t.TempDir()
	check := func(string, string) error { return nil }
	os.MkdirAll(filepath.Join(root, "data"), 0700)
	if _, e := settingsCandidates(root, check); e == nil {
		t.Fatal("missing settings accepted")
	}
	put := func(rel string) {
		p := filepath.Join(root, rel)
		os.MkdirAll(filepath.Dir(p), 0700)
		if e := os.WriteFile(p, []byte("test"), 0600); e != nil {
			t.Fatal(e)
		}
	}
	flat := filepath.Join("data", "settings.ini")
	put(flat)
	if got, e := settingsCandidates(root, check); e != nil || !reflect.DeepEqual(got, []string{flat}) {
		t.Fatal(got, e)
	}
	a := filepath.Join("data", "7952987A", "settings.ini")
	put(a)
	if got, e := settingsCandidates(root, check); e != nil || !reflect.DeepEqual(got, []string{a}) {
		t.Fatal(got, e)
	}
	b := filepath.Join("data", "other", "settings.ini")
	put(b)
	if got, e := settingsCandidates(root, check); e != nil || !reflect.DeepEqual(got, []string{a, b}) {
		t.Fatal(got, e)
	}
	if _, e := settingsCandidates(root, func(r, p string) error {
		if p == a {
			return fmt.Errorf("unsafe")
		}
		return nil
	}); e == nil {
		t.Fatal("unsafe path accepted")
	}
}
