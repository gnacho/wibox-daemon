package main

import (
	"os"
	"regexp"
	"strings"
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

// The add-on image builds with CGO_ENABLED=0 and a Home Assistant OS host is Alpine,
// so a release binary linked against glibc would not run in the one place a user is
// most likely to try it. Only the native build was affected: cross compiling turns
// cgo off by itself, which is why the arm64 artefact was already static and the
// mismatch went unnoticed until the first release carried an asset.
func TestReleaseBuildsStaticBinaries(t *testing.T) {
	raw, err := os.ReadFile("Makefile")
	if err != nil {
		t.Fatal(err)
	}
	// Every build that writes into $(DIST) is a published artefact. Matching on that
	// rather than on the shape of the target, which is the last one in the file and
	// has no blank line after it to bound a regexp with.
	lines := regexp.MustCompile(`(?m)^\t.*go build.*\$\(DIST\).*$`).FindAllString(string(raw), -1)
	if len(lines) == 0 {
		t.Fatal("Makefile: no build writes into $(DIST), so nothing produces a release artefact")
	}
	for _, line := range lines {
		if !strings.Contains(line, "CGO_ENABLED=0") {
			t.Errorf("a release artefact is built without CGO_ENABLED=0:\n%s", line)
		}
	}
}
