package optionparity

import (
	"bytes"
	"flag"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/lint/coverage"
)

var update = flag.Bool("update", false, "rewrite inventory.json and fmt/gomod/golangci-std.txt from golangci-lint's module in the module cache")

func modCache(t *testing.T) string {
	t.Helper()
	out, err := exec.Command("go", "env", "GOMODCACHE").Output()
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(string(out))
}

func schemaPath(t *testing.T) string {
	t.Helper()
	return filepath.Join(modCache(t), filepath.FromSlash(SchemaModule), filepath.FromSlash(SchemaFile))
}

func TestInventoryIsCurrent(t *testing.T) {
	cov, err := coverage.Load()
	if err != nil {
		t.Fatal(err)
	}
	committed, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range cov.Linters {
		if *update {
			break
		}
		_, listed := committed.Find(l.Name)
		covered := (l.Kind == "linter" && l.Status == coverage.Native) || (l.Kind == "formatter" && l.Status == coverage.Vxfmt)
		if listed != covered {
			t.Errorf("%s is %s in lint/coverage but listed=%t in inventory.json: go test ./conformance/optionparity -run Inventory -update", l.Name, l.Status, listed)
		}
	}
	schema, err := os.ReadFile(schemaPath(t))
	if os.IsNotExist(err) && os.Getenv("VX_SKIP_GOLANGCI_SCHEMA") != "" {
		t.Skipf("%s is not in the module cache and VX_SKIP_GOLANGCI_SCHEMA is set", SchemaFile)
	}
	if err != nil {
		t.Fatalf("%v: go mod download %s, or set VX_SKIP_GOLANGCI_SCHEMA=1", err, SchemaModule)
	}
	src := Sources{Schema: schema, Structs: map[string][]byte{}}
	for _, f := range StructFiles {
		b, err := os.ReadFile(filepath.Join(modCache(t), filepath.FromSlash(SchemaModule), filepath.FromSlash(f)))
		if err != nil {
			t.Fatal(err)
		}
		src.Structs[f] = b
	}
	for _, v := range RuntimeValues {
		b, err := os.ReadFile(filepath.Join(modCache(t), filepath.FromSlash(v.Module), filepath.FromSlash(v.File)))
		if err != nil {
			t.Fatal(err)
		}
		v.Data = b
		src.Values = append(src.Values, v)
	}
	inv, err := Build(src, cov)
	if err != nil {
		t.Fatal(err)
	}
	want, err := inv.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	if *update {
		if err := os.WriteFile("inventory.json", want, 0o600); err != nil {
			t.Fatal(err)
		}
		return
	}
	if !bytes.Equal(want, inventoryJSON) {
		t.Error("inventory.json is stale: go test ./conformance/optionparity -run Inventory -update")
	}
}
