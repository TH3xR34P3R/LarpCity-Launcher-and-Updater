package main

import "testing"

func TestChannels(t *testing.T) {
	for _, v := range []struct {
		tag  string
		pre  bool
		want string
	}{{"v1.2.5", false, "stable"}, {"v1.2.6-rc1", true, "rc"}, {"v1.2.6-test.2", true, "test"}, {"v1.2.6", true, "unknown"}, {"v1.2.6-other", false, "unknown"}} {
		if got := classify(v.tag, v.pre); got != v.want {
			t.Errorf("%s: %s", v.tag, got)
		}
	}
	if accepts("stable", "v1.2.6-rc1", true) || accepts("rc", "v1.2.6-test1", true) || !accepts("test", "v1.2.6-rc1", true) {
		t.Fatal("filter")
	}
}
