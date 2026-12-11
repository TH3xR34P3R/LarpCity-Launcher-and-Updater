package main

import (
	"regexp"
	"strings"
)

var stableTag = regexp.MustCompile(`(?i)^v?[0-9]+\.[0-9]+(?:\.[0-9]+)?(?:\+[a-z0-9.-]+)?$`)
var rcTag = regexp.MustCompile(`(?i)(^|[.\-_0-9])rc(?:[.\-_]?[0-9]+)?($|[.\-_])`)
var testTag = regexp.MustCompile(`(?i)(^|[.\-_0-9])(test|testing|nightly|dev|alpha|beta|experimental)(?:[.\-_]?[0-9]+)?($|[.\-_])`)

func classify(tag string, pre bool) string {
	tag = strings.TrimSpace(tag)
	if testTag.MatchString(tag) {
		return "test"
	}
	if rcTag.MatchString(tag) {
		return "rc"
	}
	if !pre && stableTag.MatchString(tag) {
		return "stable"
	}
	return "unknown"
}
func accepts(channel, tag string, pre bool) bool {
	c := classify(tag, pre)
	return c == "stable" || c == "rc" && (channel == "rc" || channel == "test") || c == "test" && channel == "test"
}
