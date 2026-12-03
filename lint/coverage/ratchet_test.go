package coverage_test

import (
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/lint/coverage"
)

const nativeLock = "native.lock"

func TestNativeLintersStayNative(t *testing.T) {
	inv, err := coverage.Load()
	if err != nil {
		t.Fatal(err)
	}
	var native []string
	status := map[string]coverage.Status{}
	for _, l := range inv.Linters {
		status[l.Name] = l.Status
		if l.Status == coverage.Native {
			native = append(native, l.Name)
		}
	}
	raw, err := os.ReadFile(nativeLock)
	if err != nil && (!*update || !os.IsNotExist(err)) {
		t.Fatal(err)
	}
	locked := strings.Fields(string(raw))
	if *update {
		for _, n := range native {
			if !slices.Contains(locked, n) {
				locked = append(locked, n)
			}
		}
		slices.Sort(locked)
		if err := os.WriteFile(nativeLock, []byte(strings.Join(locked, "\n")+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for _, n := range locked {
		if status[n] != coverage.Native {
			t.Errorf("%s is locked as native in %s but is %q in golangci.json: restore the port, or remove its line from the lock in a reviewed change", n, nativeLock, status[n])
		}
	}
	for _, n := range native {
		if !slices.Contains(locked, n) {
			t.Errorf("%s is native but not in %s: go test ./lint/coverage -update", n, nativeLock)
		}
	}
}
