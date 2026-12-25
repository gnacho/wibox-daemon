package main

import (
	"os"
	"regexp"
	"testing"
)

// The add-on build downloads the daemon sources from the tag named in the
// Dockerfile. If it lags behind config.yaml, Home Assistant shows the new
// version and runs the old binary, as happened with 0.10.54.
func TestAddonBuildsTheVersionItAnnounces(t *testing.T) {
	read := func(path string, re *regexp.Regexp) string {
		t.Helper()
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		m := re.FindSubmatch(raw)
		if m == nil {
			t.Fatalf("%s: no version found", path)
		}
		return string(m[1])
	}
	config := read("wibox/config.yaml", regexp.MustCompile(`(?m)^version:\s*"([^"]+)"`))
	docker := read("wibox/Dockerfile", regexp.MustCompile(`(?m)^ARG WIBOX_VERSION=(\S+)`))
	if config != docker {
		t.Fatalf("wibox/config.yaml announces %s but wibox/Dockerfile builds %s", config, docker)
	}
}
