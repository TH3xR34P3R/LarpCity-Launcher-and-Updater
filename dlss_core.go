package main

import (
	"crypto/sha256"
	"debug/pe"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

var names = []string{"nvngx_dlss.dll", "nvngx_dlssg.dll", "nvngx_dlssd.dll"}

func digest(p string) (string, error) {
	f, e := os.Open(p)
	if e != nil {
		return "", e
	}
	defer f.Close()
	h := sha256.New()
	_, e = io.Copy(h, f)
	return fmt.Sprintf("%x", h.Sum(nil)), e
}
func validDLL(p, name string) error {
	if !strings.EqualFold(filepath.Base(p), name) {
		return fmt.Errorf("Expected filename %s", name)
	}
	f, e := pe.Open(p)
	if e != nil {
		return e
	}
	defer f.Close()
	if f.Machine != pe.IMAGE_FILE_MACHINE_AMD64 || f.Characteristics&0x2000 == 0 {
		return fmt.Errorf("Not an x64 DLL")
	}
	return nil
}
func copyNew(src, dst string) error {
	in, e := os.Open(src)
	if e != nil {
		return e
	}
	defer in.Close()
	out, e := os.OpenFile(dst, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return e
	}
	_, e = io.Copy(out, in)
	if e == nil {
		e = out.Sync()
	}
	ce := out.Close()
	if e == nil {
		e = ce
	}
	if e != nil {
		os.Remove(dst)
	}
	return e
}
func replace(root, backupRoot, src, name string, verify func(string) error, stopped func() error, move func(string, string) error) (string, error) {
	allowed := false
	for _, n := range names {
		if name == n {
			allowed = true
		}
	}
	if !allowed {
		return "", fmt.Errorf("Unsupported library")
	}
	if _, e := os.Stat(filepath.Join(root, "bin", "larp.exe")); e != nil {
		return "", fmt.Errorf("Select Larp installation root: %w", e)
	}
	dst := filepath.Join(root, "bin", "dlss", name)
	if e := validDLL(dst, name); e != nil {
		return "", e
	}
	if e := validDLL(src, name); e != nil {
		return "", e
	}
	if e := stopped(); e != nil {
		return "", e
	}
	dir := filepath.Join(backupRoot, time.Now().UTC().Format("20060102-150405.000000000"))
	if e := os.MkdirAll(dir, 0700); e != nil {
		return "", e
	}
	backup := filepath.Join(dir, name)
	if e := copyNew(dst, backup); e != nil {
		return "", e
	}
	a, e := digest(dst)
	if e != nil {
		return backup, e
	}
	b, e := digest(backup)
	if e != nil || a != b {
		return backup, fmt.Errorf("Backup verification failed")
	}
	stage := filepath.Join(filepath.Dir(dst), fmt.Sprintf(".swapper-%d.dll", time.Now().UnixNano()))
	if e := copyNew(src, stage); e != nil {
		return backup, e
	}
	defer os.Remove(stage)
	if e := verify(stage); e != nil {
		return backup, e
	}
	if e := stopped(); e != nil {
		return backup, e
	}
	c, e := digest(dst)
	if e != nil || c != a {
		return backup, fmt.Errorf("Target changed during operation")
	}
	if e := move(stage, dst); e != nil {
		return backup, e
	}
	return backup, nil
}
