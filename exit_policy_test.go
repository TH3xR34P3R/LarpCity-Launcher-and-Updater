package main

import (
	"strings"
	"testing"
)

func TestExitPrompt(t *testing.T) {
	a, b := exitPrompt("Standalone cache task", true, true, false)
	if a != "Cache task in progress" || !strings.Contains(b, "cannot be restored") {
		t.Fatal(a, b)
	}
	a, b = exitPrompt("Installing build", true, false, true)
	if a != "Operation in progress" || !strings.Contains(b, "already scheduled") {
		t.Fatal(a, b)
	}
}
