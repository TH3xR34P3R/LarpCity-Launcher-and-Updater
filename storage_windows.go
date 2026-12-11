package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"time"
	"unsafe"
)

var restartFolder, restartExe string

func pickFolder(prompt string) string {
	var display, path [260]uint16
	title := syscall.StringToUTF16Ptr(prompt)
	bi := browseInfo{Owner: hwnd, Display: uintptr(unsafe.Pointer(&display[0])), Title: uintptr(unsafe.Pointer(title)), Flags: 0x41}
	pidl, _, _ := shell.NewProc("SHBrowseForFolderW").Call(uintptr(unsafe.Pointer(&bi)))
	runtime.KeepAlive(title)
	if pidl == 0 {
		return ""
	}
	defer ole.NewProc("CoTaskMemFree").Call(pidl)
	ok, _, _ := shell.NewProc("SHGetPathFromIDListW").Call(pidl, uintptr(unsafe.Pointer(&path[0])))
	if ok == 0 {
		return ""
	}
	return filepath.Clean(syscall.UTF16ToString(path[:]))
}
func initStorage(root string) error {
	if !filepath.IsAbs(root) {
		return fmt.Errorf("Select an absolute backup folder")
	}
	if e := safe(filepath.VolumeName(root)+string(filepath.Separator), root[len(filepath.VolumeName(root))+1:]); e != nil {
		return e
	}
	if _, e := os.Stat(filepath.Join(root, "bin", "larp.exe")); e == nil {
		return fmt.Errorf("Do not select the game installation as backup storage")
	}
	home = filepath.Join(root, "UpdaterData")
	if e := safe(root, "UpdaterData"); e != nil {
		return e
	}
	if e := os.MkdirAll(home, 0700); e != nil {
		return e
	}
	f, e := os.CreateTemp(home, ".write-test-")
	if e != nil {
		return e
	}
	name := f.Name()
	e = f.Close()
	if e != nil {
		return e
	}
	// A scanner may briefly hold the closed probe without delete sharing.
	// Retry only transient Windows sharing/lock violations; never bypass a persistent failure.
	return removeStorageProbe(name, os.Remove, time.Sleep)
}

func storagePointerPath() (string, error) {
	exe, e := os.Executable()
	if e != nil {
		return "", e
	}
	return filepath.Join(filepath.Dir(exe), "LarpcityLauncherUpdater.ini"), nil
}
func readStoragePointer() (string, error) {
	p, e := storagePointerPath()
	if e != nil {
		return "", e
	}
	if e = safe(filepath.Dir(p), filepath.Base(p)); e != nil {
		return "", e
	}
	b, e := os.ReadFile(p)
	for _, name := range []string{"LarpLauncherUpdater.ini", "storage.ini"} {
		if !os.IsNotExist(e) {
			break
		}
		legacy := filepath.Join(filepath.Dir(p), name)
		if e = safe(filepath.Dir(legacy), name); e != nil {
			return "", e
		}
		b, e = os.ReadFile(legacy)
	}
	if e != nil {
		return "", e
	}
	return parseStoragePointer(string(b))
}
func writeStoragePointer(root string) error {
	p, e := storagePointerPath()
	if e != nil {
		return e
	}
	if e = safe(filepath.Dir(p), filepath.Base(p)); e != nil {
		return e
	}
	data := "[Storage]\r\nBackupFolder=" + root + "\r\n"
	if b, e := os.ReadFile(p); e == nil && string(b) == data {
		return nil
	}
	f, e := os.CreateTemp(filepath.Dir(p), ".LarpcityLauncherUpdater-*.tmp")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	_, e = f.WriteString(data)
	if e == nil {
		e = f.Sync()
	}
	ce := f.Close()
	if e != nil {
		return e
	}
	if ce != nil {
		return ce
	}
	return dlssMove(f.Name(), p)
}
