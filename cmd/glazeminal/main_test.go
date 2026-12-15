package main

import "testing"

func TestVersionLine(t *testing.T) {
	if got := versionLine(); got != "glazeminal dev" {
		t.Fatalf("sem ldflags: %q", got)
	}
	old := version
	defer func() { version = old }()
	version = "0.1.0-rc.1"
	if got := versionLine(); got != "glazeminal 0.1.0-rc.1" {
		t.Fatalf("%q", got)
	}
}
