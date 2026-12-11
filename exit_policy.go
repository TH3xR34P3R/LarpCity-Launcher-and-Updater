package main

import "strings"

func exitPrompt(op string, cache, clean, queued bool) (string, string) {
	if op == "" {
		op = "Working"
	}
	if cache {
		if clean {
			op += ": cleaning shader caches. Deleted files cannot be restored."
		} else {
			op += ": indexing shader caches. Cancellation preserves the previous completed index."
		}
	}
	body := op + "\n\nYes: Exit when all work finishes. No: Stay open. Cancel: Keep current choice."
	if queued {
		body += "\nExit is already scheduled."
	}
	if cache && strings.HasPrefix(op, "Standalone cache task") {
		return "Cache task in progress", op + "\n\nYes: Exit when finished. No: Cancel task and exit safely. Cancel: Keep current choice."
	}
	return "Operation in progress", body + "\nInstallation and backup work will not be interrupted."
}
