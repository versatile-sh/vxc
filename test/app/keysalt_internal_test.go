package app

import (
	"maps"
	"slices"
	"testing"
)

func TestTheResultSaltNamesTheToolchainAndTargetNeverAMachinePath(t *testing.T) {
	base := map[string]string{"GOVERSION": "go1.27.3", "GOROOT": "/runner-a/go", "GOOS": "linux", "GOARCH": "amd64", "CGO_ENABLED": "1", "CC": "gcc", "GOFLAGS": ""}
	salt := func(env map[string]string, args ...string) []string {
		return keySalt(flagsFrom(env, args), loaded{env: env})
	}
	want := salt(base)
	moved := maps.Clone(base)
	moved["GOROOT"] = "/another/runner/go"
	if !slices.Equal(salt(moved), want) {
		t.Fatal("a different GOROOT path changed the salt, so a restored cache would miss on another machine")
	}
	changes := map[string]func(map[string]string) []string{
		"toolchain version": func(e map[string]string) []string { e["GOVERSION"] = "go1.27.4"; return salt(e) },
		"target os":         func(e map[string]string) []string { e["GOOS"] = "darwin"; return salt(e) },
		"target arch":       func(e map[string]string) []string { e["GOARCH"] = "arm64"; return salt(e) },
		"cgo":               func(e map[string]string) []string { e["CGO_ENABLED"] = "0"; return salt(e) },
		"c compiler":        func(e map[string]string) []string { e["CC"] = "clang"; return salt(e) },
		"experiment":        func(e map[string]string) []string { e["GOEXPERIMENT"] = "synctest"; return salt(e) },
		"environment tags":  func(e map[string]string) []string { e["GOFLAGS"] = "-tags=integration"; return salt(e) },
		"command line tags": func(e map[string]string) []string { return salt(e, "-tags=integration") },
		"race":              func(e map[string]string) []string { return salt(e, "-race") },
	}
	for name, change := range changes {
		if slices.Equal(change(maps.Clone(base)), want) {
			t.Errorf("a changed %s left the salt as it was, so a stale result could be replayed", name)
		}
	}
}

func TestKeptBinariesAreKeptPerRepositoryRoot(t *testing.T) {
	a := options{cache: "/cache", root: "/runner-a/repo"}.binaries()
	b := options{cache: "/cache", root: "/runner-b/repo"}.binaries()
	if a == b || a.dir("p") == b.dir("p") {
		t.Fatal("a binary built in one checkout would be reused in another, with the first one's source paths inside it")
	}
	if again := (options{cache: "/cache", root: "/runner-a/repo"}).binaries(); again != a {
		t.Fatal("the binary directory of one root must be stable")
	}
}
