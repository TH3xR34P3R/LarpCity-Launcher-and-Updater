package main

import (
	"fmt"
	"os"
	"path/filepath"
)

// Discover existing settings only, never create a guessed profile.
func settingsCandidates(root string, check func(string, string) error) ([]string, error) {
	if err := check(root, "data"); err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(filepath.Join(root, "data"))
	if err != nil {
		return nil, err
	}
	var out []string
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		rel := filepath.Join("data", entry.Name(), "settings.ini")
		if err := check(root, rel); err != nil {
			return nil, err
		}
		info, err := os.Lstat(filepath.Join(root, rel))
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return nil, err
		}
		if info.Mode().IsRegular() {
			out = append(out, rel)
		}
	}
	if len(out) > 0 {
		return out, nil
	}
	rel := filepath.Join("data", "settings.ini")
	if err := check(root, rel); err != nil {
		return nil, err
	}
	info, err := os.Lstat(filepath.Join(root, rel))
	if err == nil && info.Mode().IsRegular() {
		return []string{rel}, nil
	}
	if err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	return nil, fmt.Errorf("No profile settings.ini found under %s. Launch Larpcity once to generate a profile.", filepath.Join(root, "data"))
}
