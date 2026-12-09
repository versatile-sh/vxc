package app_test

import (
	"bufio"
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/lint/app"
	"github.com/versatile-sh/vxc/lint/app/internal/vxlinttest"
	"github.com/versatile-sh/vxc/lint/migrate"
)

type looseBoolRow struct{ key, value, verdict string }

func looseBoolPeer(t *testing.T) []looseBoolRow {
	t.Helper()
	f, err := os.Open(filepath.Join("testdata", "loosebool", "peer.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []looseBoolRow
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		if line := sc.Text(); line != "" && !strings.HasPrefix(line, "#") {
			c := strings.Split(line, "\t")
			rows = append(rows, looseBoolRow{c[0], c[1], c[2]})
		}
	}
	return rows
}

func looseBoolDir(t *testing.T, key, value string) string {
	t.Helper()
	dir := t.TempDir()
	body := "version: \"2\"\nlinters:\n  default: none\n  enable: [nolintlint]\n  settings:\n    nolintlint:\n      " + key + ": " + value + "\n"
	if section, name, ok := strings.Cut(key, "."); ok {
		body = "version: \"2\"\nlinters:\n  default: none\n  enable: [nolintlint]\n" + section + ":\n  " + name + ": " + value + "\n"
	}
	vxlinttest.Write(t, dir, map[string]string{"go.mod": "module example.com/m\n\ngo 1.22\n", ".golangci.yml": body, "a.go": "package a\n"})
	return dir
}

func looseBoolRead(t *testing.T, key, value string) string {
	t.Helper()
	dir := looseBoolDir(t, key, value)
	res, ok, err := migrate.Golangci(dir, dir)
	if err != nil || !ok {
		t.Fatalf("%s: %s: read through: ok %v, %v", key, value, ok, err)
	}
	b, err := json.Marshal(res)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestBoolSettingsDecodeLooselyAsGolangciLint(t *testing.T) {
	canon := map[string]map[string]string{}
	for _, key := range []string{"allow-unused", "require-specific", "run.tests", "issues.uniq-by-line"} {
		canon[key] = map[string]string{"true": looseBoolRead(t, key, "true"), "false": looseBoolRead(t, key, "false")}
		if canon[key]["true"] == canon[key]["false"] {
			t.Fatalf("%s: true and false read the same, the test cannot tell them apart", key)
		}
	}
	for _, row := range looseBoolPeer(t) {
		t.Run(row.key+"="+row.value, func(t *testing.T) {
			if row.verdict == "3" {
				var errOut bytes.Buffer
				code := app.Tool{}.Main("vxlint", []string{looseBoolDir(t, row.key, row.value)}, io.Discard, &errOut)
				if code != 3 || !strings.Contains(errOut.String(), row.key[strings.LastIndex(row.key, ".")+1:]) {
					t.Fatalf("exit %d, stderr %q; golangci-lint 2.15.0 refuses the value with exit 3", code, errOut.String())
				}
				return
			}
			if got := looseBoolRead(t, row.key, row.value); got != canon[row.key][row.verdict] {
				t.Fatalf("read as\n%s\ngolangci-lint 2.15.0 reads the value as %s:\n%s", got, row.verdict, canon[row.key][row.verdict])
			}
		})
	}
}
