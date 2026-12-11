package main

import (
	"fmt"
	"strings"
)

func parseStoragePointer(s string) (string, error) {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	lines := strings.Split(strings.TrimSuffix(s, "\n"), "\n")
	if len(lines) != 2 || lines[0] != "[Storage]" || !strings.HasPrefix(lines[1], "BackupFolder=") {
		return "", fmt.Errorf("Invalid LarpcityLauncherUpdater.ini format")
	}
	p := strings.TrimPrefix(lines[1], "BackupFolder=")
	if p == "" || strings.ContainsAny(p, "\r\n\x00") {
		return "", fmt.Errorf("Invalid backup folder pointer")
	}
	return p, nil
}
