package main

import "testing"

func TestConfigChoices(t *testing.T) {
	b := "; Values: default, 30, 40, 60. Takes effect at once.\r\nframe_rate = default ; keep\r\nunknown = x\r\n"
	e := parseConfig(b, "settings.ini")
	if len(e) != 2 || len(e[0].choices) != 4 || len(e[1].choices) != 0 {
		t.Fatal(e)
	}
	if got := replaceConfig(b, e[0], "60"); got != "; Values: default, 30, 40, 60. Takes effect at once.\r\nframe_rate = 60 ; keep\r\nunknown = x\r\n" {
		t.Fatal(got)
	}
}

func TestConfigPresentation(t *testing.T) {
	if configSection("[picture] frame_rate") != "Picture" || configLabel("[picture] frame_rate") != "Frame rate" || configSection("profile") != "General" {
		t.Fatal("incorrect presentation")
	}
}
func TestControlsTemplate(t *testing.T) {
	b := "enabled = 0\r\n"
	e := mergeControlEntries(b, "move_up = W\nmove_down = S\n")
	if len(e) != 3 || choiceLabel(e[0], "0") != "Disabled" || e[1].line != -1 {
		t.Fatal(e)
	}
	if got := replaceConfig(b, e[1], "UP"); got != "enabled = 0\r\nmove_up = UP\r\n" {
		t.Fatal(got)
	}
}

func TestDocumentedMultiwordChoices(t *testing.T) {
	for _, tc := range []struct {
		desc string
		n    int
	}{
		{"HUD placement. Values: default, centered, screen edges. Takes effect at once.", 3},
		{"Values: default, native, ultra quality, quality, balanced, performance, ultra performance.", 7},
		{"Values: default, 50%, 75%, 100%, 125%, 150%.", 6},
		{"Values: default, -0.75, +0.25, 1.0.", 4},
		{"Values: default, or a number lower than the game's own.", 0},
	} {
		if got := documentedChoices(tc.desc); len(got) != tc.n {
			t.Fatalf("%s: %v", tc.desc, got)
		}
	}
	e := parseConfig("; Values: default, native,\n; ultra quality, balanced. Takes effect at once.\nupscaler_mode = balanced\n", "settings.ini")
	if len(e) != 1 || len(e[0].choices) != 4 {
		t.Fatal(e)
	}
}
func TestAdvancedChoices(t *testing.T) {
	e := parseConfig("; Values: default, 0 to 30. Takes effect at once.\ngamma = default\n; Values: default, 0 to 4.\nlens = default\n", "settings.ini")
	if len(e[0].choices) != 32 || len(e[1].choices) != 6 {
		t.Fatal(e)
	}
	b := parseConfig("; default, 6236, 3977, as 2000\nstream_budget = default\n", "options.ini")[0]
	if !b.custom || !validAdvanced(b, "2500") || validAdvanced(b, "Custom...") {
		t.Fatal(b)
	}
}
