package resultcache

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/versatile-sh/vxc/kit/load"
)

func cgoPackage(t *testing.T, modCache, dir, directives string) *load.Package {
	t.Helper()
	full := filepath.Join(modCache, dir)
	if err := os.MkdirAll(full, 0o750); err != nil {
		t.Fatal(err)
	}
	src := "package x\n\n/*\n" + directives + "\n*/\nimport \"C\"\n"
	if err := os.WriteFile(filepath.Join(full, "x.go"), []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}
	return &load.Package{ImportPath: "example.com/x", Name: "x", Dir: full, Cgo: true, CgoFiles: []string{"x.go"}, Module: &load.Module{Path: "example.com/x", Version: "v1.0.0"}}
}

func TestCgoSpoilsOnlyWhatTheModuleVersionDoesNotPin(t *testing.T) {
	mc := t.TempDir()
	s := &Sources{Now: time.Now, ModCache: mc}
	for name, tc := range map[string]struct {
		directives string
		spoils     bool
	}{
		"bundled C with libc":       {"#cgo CFLAGS: -DX=1\n#cgo LDFLAGS: -lm\n#cgo linux LDFLAGS: -ldl", false},
		"pkg-config":                {"#cgo pkg-config: sqlite3", true},
		"a system library":          {"#cgo LDFLAGS: -lsqlite3", true},
		"a system library per OS":   {"#cgo linux LDFLAGS: -lm -licuuc", true},
		"a framework":               {"#cgo darwin LDFLAGS: -framework CoreFoundation", true},
		"a linker flag library":     {"#cgo LDFLAGS: -Wl,-lz", true},
		"a linker flag libc":        {"#cgo LDFLAGS: -Wl,-lm", false},
		"an absolute archive":       {"#cgo LDFLAGS: /usr/lib/libz.a", true},
		"an absolute shared object": {"#cgo LDFLAGS: /usr/lib/libz.so.1", true},
		"a bundled archive":         {"#cgo LDFLAGS: ${SRCDIR}/libz.a", false},
		"flags without a directive": {"", false},
	} {
		p := cgoPackage(t, mc, "mod/"+filepath.Base(name), tc.directives)
		if got := s.cgoSpoils(p); got != tc.spoils {
			t.Fatalf("%s: cgoSpoils = %v, want %v", name, got, tc.spoils)
		}
	}
	outside := cgoPackage(t, t.TempDir(), "x", "#cgo LDFLAGS: -lm")
	if !s.cgoSpoils(outside) {
		t.Fatal("a cgo package outside the module cache must spoil the key")
	}
	unversioned := cgoPackage(t, mc, "unversioned", "#cgo LDFLAGS: -lm")
	unversioned.Module = &load.Module{Path: "example.com/x"}
	if !s.cgoSpoils(unversioned) {
		t.Fatal("a cgo package without a module version must spoil the key")
	}
	missing := cgoPackage(t, mc, "missing", "#cgo LDFLAGS: -lm")
	missing.CgoFiles = []string{"gone.go"}
	if !s.cgoSpoils(missing) {
		t.Fatal("a cgo file that cannot be read must spoil the key")
	}
	std := &load.Package{ImportPath: "net", Standard: true, Cgo: true}
	if s.cgoSpoils(std) {
		t.Fatal("a standard cgo package is covered by the toolchain in the salt")
	}
}

func TestCgoLDFlagsFromTheEnvironmentSpoil(t *testing.T) {
	mc := t.TempDir()
	p := cgoPackage(t, mc, "mod/x", "#cgo LDFLAGS: -lm")
	for flags, spoils := range map[string]bool{"": false, "-lm": false, "-L/opt/lib -lz": true, "-framework Security": true, "-Wl,-lz": true, "/usr/lib/libz.a": true} {
		s := &Sources{Now: time.Now, ModCache: mc, LDFlags: flags}
		if got := s.cgoSpoils(p); got != spoils {
			t.Fatalf("CGO_LDFLAGS=%q: cgoSpoils = %v, want %v", flags, got, spoils)
		}
	}
}
