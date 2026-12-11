package main

import (
	"debug/pe"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

var components = []string{"dxgi.dll", "renodx-dlss5.addon64", "nvngx_dlssnr.dll"}

func deploy(root, journal, kit string, stop func() error) error {
	if _, e := os.Stat(filepath.Join(root, "bin", "larp.exe")); e != nil {
		return e
	}
	if e := stop(); e != nil {
		return e
	}
	bin := filepath.Join(root, "bin")
	if _, e := os.Stat(journal); !os.IsNotExist(e) {
		return fmt.Errorf("Restore previous deployment first")
	}
	hashes := map[string]string{}
	for _, n := range components {
		p := filepath.Join(kit, n)
		f, e := pe.Open(p)
		if e != nil {
			return fmt.Errorf("%s: %w", n, e)
		}
		ok := f.Machine == pe.IMAGE_FILE_MACHINE_AMD64 && f.Characteristics&0x2000 != 0
		f.Close()
		if !ok {
			return fmt.Errorf("Not x64 DLL: %s", n)
		}
		if _, e = os.Lstat(filepath.Join(bin, n)); !os.IsNotExist(e) {
			return fmt.Errorf("Existing %s: refusing overwrite", n)
		}
		h, e := digest(p)
		if e != nil {
			return e
		}
		hashes[n] = h
	}
	b, _ := json.MarshalIndent(hashes, "", "  ")
	f, e := os.OpenFile(journal, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return e
	}
	_, e = f.Write(b)
	if e == nil {
		e = f.Sync()
	}
	f.Close()
	if e != nil {
		return e
	}
	for _, n := range components {
		if e := stop(); e != nil {
			return e
		}
		if e := copyNew(filepath.Join(kit, n), filepath.Join(bin, n)); e != nil {
			return e
		}
		h, e := digest(filepath.Join(bin, n))
		if e != nil || h != hashes[n] {
			return fmt.Errorf("Hash mismatch: %s", n)
		}
	}
	return nil
}
func restore(root, j string, stop func() error) error {
	if e := stop(); e != nil {
		return e
	}
	b, e := os.ReadFile(j)
	if e != nil {
		return e
	}
	m := map[string]string{}
	if e = json.Unmarshal(b, &m); e != nil {
		return e
	}
	for n := range m {
		if n != "dxgi.dll" && n != "renodx-dlss5.addon64" && n != "nvngx_dlssnr.dll" && n != "nvngx_dlss.dll" {
			return fmt.Errorf("Unknown journal entry")
		}
		p := filepath.Join(root, "bin", n)
		h, e := digest(p)
		if os.IsNotExist(e) {
			continue
		}
		if e != nil || h != m[n] {
			return fmt.Errorf("Changed file: %s; inspect manually", n)
		}
	}
	for n := range m {
		if e := stop(); e != nil {
			return e
		}
		e := os.Remove(filepath.Join(root, "bin", n))
		if e != nil && !os.IsNotExist(e) {
			return e
		}
	}
	return os.Remove(j)
}
func diagnostics(root string) string {
	b, e := os.ReadFile(filepath.Join(root, "bin", "ReShade.log"))
	if e != nil {
		return e.Error()
	}
	var lines []string
	for _, l := range strings.Split(string(b), "\n") {
		s := strings.ToLower(l)
		if strings.Contains(s, "neural") || strings.Contains(s, "renodx") || strings.Contains(s, "feature 18") || strings.Contains(s, "error") {
			lines = append(lines, l)
		}
	}
	if len(lines) > 20 {
		lines = lines[len(lines)-20:]
	}
	return "Log evidence (may be stale; not proof of output):\r\n" + strings.Join(lines, "\r\n")
}
