package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"
)

func dlssSelect(title, body string, choices []string) int {
	r := themedDialog(hwnd, ptr(body), ptr(title), 0x34, choices)
	if r < 1000 || int(r-1000) >= len(choices) {
		return -1
	}
	return int(r - 1000)
}
func dlssPS(script, path string) (string, error) {
	c := exec.Command(filepath.Join(os.Getenv("SystemRoot"), "System32", "WindowsPowerShell", "v1.0", "powershell.exe"), "-NoProfile", "-NonInteractive", "-Command", script)
	c.Env = append(os.Environ(), "LARP_SWAPPER_FILE="+path)
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	b, e := c.CombinedOutput()
	return strings.TrimSpace(string(b)), e
}
func dlssVerify(p string) error {
	s, e := dlssPS(`$s=Get-AuthenticodeSignature -LiteralPath $env:LARP_SWAPPER_FILE; if($s.Status -ne 'Valid' -or $s.SignerCertificate.Subject -notmatch '(?i)(^|,\s*)O=NVIDIA Corporation(,|$)'){exit 1}; 'OK'`, p)
	if e != nil || s != "OK" {
		return fmt.Errorf("NVIDIA signature verification failed: %s", s)
	}
	return nil
}
func dlssMove(a, b string) error {
	r, _, e := kernel.NewProc("MoveFileExW").Call(ptr(a), ptr(b), 9)
	if r == 0 {
		return e
	}
	return nil
}
func dlssPathSafe(p string) error {
	v := filepath.VolumeName(p) + string(filepath.Separator)
	if !filepath.IsAbs(p) {
		return fmt.Errorf("Absolute path required")
	}
	return safe(v, strings.TrimPrefix(p, v))
}
func dlssManage() {
	root, e := beginTool("DLSS 5 management")
	if e != nil {
		toolError(e)
		return
	}
	async := false
	defer func() {
		if !async {
			endTool()
		}
	}()
	sum := sha256.Sum256([]byte(strings.ToLower(filepath.Clean(root))))
	base := filepath.Join(backupRoot, "DLSSBackups", fmt.Sprintf("%x", sum[:12]))
	if e = dlssPathSafe(base); e != nil {
		toolError(e)
		return
	}
	if within(root, backupRoot) {
		toolError(fmt.Errorf("Backup must be outside game"))
		return
	}
	if e = os.MkdirAll(base, 0700); e != nil {
		toolError(e)
		return
	}
	journal := filepath.Join(base, "neural-test.json")
	actions := []string{"Inspect installed DLSS", "Swap signed NVIDIA DLL", "Restore backed-up DLL", "Deploy experimental DLSS 5 neural kit", "Remove experimental DLSS 5 neural kit", "Read ReShade diagnostics", "Check / run DLSS Nexus"}
	a := dlssSelect("DLSS 5 management", "DLSS 5 experimental integration and standard DLSS library management. No automatic reapplication.", actions)
	if a < 0 {
		return
	}
	var result string
	switch a {
	case 0, 1, 2:
		i := dlssSelect("DLSS library", "Select library. Ray Reconstruction DLL presence does not establish game support.", names)
		if i < 0 {
			return
		}
		n := names[i]
		dst := filepath.Join(root, "bin", "dlss", n)
		if e = dlssPathSafe(dst); e != nil {
			break
		}
		if a == 0 {
			var h, v string
			h, e = digest(dst)
			if e == nil {
				v, e = dlssPS(`(Get-Item -LiteralPath $env:LARP_SWAPPER_FILE).VersionInfo.FileVersion`, dst)
			}
			result = n + "\nVersion: " + v + "\nSHA256: " + h
			break
		}
		var src string
		if a == 1 {
			src = dlssPickFile()
		} else {
			var list []string
			entries, _ := os.ReadDir(base)
			for j := len(entries) - 1; j >= 0; j-- {
				if !entries[j].IsDir() {
					continue
				}
				p := filepath.Join(base, entries[j].Name(), n)
				if st, er := os.Stat(p); er == nil && st.Mode().IsRegular() {
					list = append(list, p)
				}
			}
			if len(list) == 0 {
				e = fmt.Errorf("No backups for %s", n)
				break
			}
			j := dlssSelect("DLSS restore", "Choose backup; current DLL is backed up first.", list)
			if j < 0 {
				return
			}
			src = list[j]
		}
		if src == "" {
			return
		}
		if e = dlssPathSafe(src); e != nil {
			break
		}
		if themedMessage(hwnd, ptr("Replace "+dst+" with\n"+src+"?"), ptr("DLSS confirmation"), 0x34) != 6 {
			return
		}
		var p string
		p, e = replace(root, base, src, n, dlssVerify, running, dlssMove)
		result = "Backup: " + p
	case 3, 4:
		if e = dlssPathSafe(journal); e != nil {
			break
		}
		for _, n := range components {
			if e = dlssPathSafe(filepath.Join(root, "bin", n)); e != nil {
				break
			}
		}
		if e != nil {
			break
		}
		if a == 3 {
			kit := pickFolder("Select experimental kit folder")
			if kit == "" {
				return
			}
			for _, n := range components {
				if e = dlssPathSafe(filepath.Join(kit, n)); e != nil {
					break
				}
			}
			if e != nil {
				break
			}
			if themedMessage(hwnd, ptr("Deploy unsigned third-party experimental DLLs? They may execute in the game and write their own data. Existing files will not be overwritten."), ptr("DLSS confirmation"), 0x34) != 6 {
				return
			}
			e = deploy(root, journal, kit, running)
			result = "Experimental kit deployed"
		} else {
			if themedMessage(hwnd, ptr("Remove only unchanged components recorded in the deployment journal?"), ptr("DLSS confirmation"), 0x34) != 6 {
				return
			}
			e = restore(root, journal, running)
			result = "Experimental kit removed"
		}
	case 5:
		result = diagnostics(root)
	case 6:
		if themedMessage(hwnd, ptr("Check GitHub for DLSS Nexus? Only a changed release is downloaded. Close Nexus first. Updating replaces the managed current folder, including any settings stored inside it. Legacy folders are left untouched."), ptr("DLSS confirmation"), 0x34) != 6 {
			return
		}
		p := filepath.Join(backupRoot, "Tools", "DLSSNexus")
		if e = dlssPathSafe(p); e != nil {
			break
		}
		async = true
		phase("DLSS Nexus download")
		logf("DLSS Nexus: downloading and verifying package…")
		go func() {
			path, downloaded, err := downloadNexus(p)
			message := "DLSS Nexus downloaded and verified (not executed).\n" + path
			if !downloaded && err == nil {
				message = "DLSS Nexus is already up to date. No download needed."
			}
			if err != nil {
				message = "DLSS Nexus download failed: " + err.Error()
			}
			logf("%s", message)
			mu.Lock()
			nexusResult = message
			if err == nil {
				nexusPath = path
			} else {
				nexusPath = ""
			}
			busy = false
			mu.Unlock()
		}()
		return
	}
	if e != nil {
		toolError(e)
		return
	}
	logf("DLSS: %s", result)
	themedMessage(hwnd, ptr(result), ptr("DLSS 5 management"), 0x40)
}
func dlssPickFile() string {
	type ofn struct {
		Size                                   uint32
		Owner, Instance, Filter, Custom        uintptr
		MaxCustom, FilterIndex                 uint32
		File                                   uintptr
		MaxFile                                uint32
		FileTitle                              uintptr
		MaxTitle                               uint32
		Initial, Title                         uintptr
		Flags                                  uint32
		Offset, Extension                      uint16
		DefExt, Data, Hook, Template, Reserved uintptr
		Reserved2, FlagsEx                     uint32
	}
	b := make([]uint16, 32768)
	filter := []uint16{}
	for _, s := range []string{"NVIDIA DLL", "*.dll", ""} {
		filter = append(filter, syscall.StringToUTF16(s)...)
	}
	o := ofn{Owner: hwnd, Filter: uintptr(unsafe.Pointer(&filter[0])), File: uintptr(unsafe.Pointer(&b[0])), MaxFile: uint32(len(b)), Flags: 0x1808, Title: ptr("Select replacement DLL")}
	o.Size = uint32(unsafe.Sizeof(o))
	r, _, _ := syscall.NewLazyDLL("comdlg32.dll").NewProc("GetOpenFileNameW").Call(uintptr(unsafe.Pointer(&o)))
	if r == 0 {
		return ""
	}
	return syscall.UTF16ToString(b)
}

func runDownloadedNexus(path string) error {
	if err := dlssPathSafe(path); err != nil {
		return err
	}
	st, err := os.Stat(path)
	if err != nil {
		return err
	}
	if !st.Mode().IsRegular() {
		return fmt.Errorf("Nexus executable is not a regular file")
	}
	c := exec.Command(path)
	c.Dir = filepath.Dir(path)
	if err = c.Start(); err != nil {
		return err
	}
	logf("DLSS Nexus launched with explicit user approval: %s", path)
	go func() { _ = c.Wait() }()
	return nil
}
