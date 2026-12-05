package optionparity

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

const standardList = "pkg/goformatters/gci/internal/section/standard_list.go"

var standardEntry = regexp.MustCompile(`(?m)^\s*"([^"]+)":\s*\{\},$`)

func TestGciStandardTableIsThePeers(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(modCache(t), filepath.FromSlash(SchemaModule), filepath.FromSlash(standardList)))
	if os.IsNotExist(err) && os.Getenv("VX_SKIP_GOLANGCI_SCHEMA") != "" {
		t.Skipf("%s is not in the module cache and VX_SKIP_GOLANGCI_SCHEMA is set", standardList)
	}
	if err != nil {
		t.Fatalf("%v: go mod download %s, or set VX_SKIP_GOLANGCI_SCHEMA=1", err, SchemaModule)
	}
	var names []string
	for _, m := range standardEntry.FindAllStringSubmatch(string(raw), -1) {
		names = append(names, m[1])
	}
	slices.Sort(names)
	want := strings.Join(names, "\n") + "\n"
	path := filepath.Join("..", "..", "..", "fmt", "gomod", "golangci-std.txt")
	if *update {
		if err := os.WriteFile(path, []byte(want), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(names) == 0 || string(got) != want {
		t.Errorf("fmt/gomod/golangci-std.txt is not the %d packages of %s: go test ./conformance/optionparity -run GciStandard -update", len(names), standardList)
	}
}
