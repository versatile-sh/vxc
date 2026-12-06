package migrate

import (
	"bytes"
	"errors"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var update = flag.Bool("update", false, "rewrite the golden files")

func run(t *testing.T, args ...string) (string, error) {
	t.Helper()
	var out, errOut bytes.Buffer
	err := Run(args, &out, &errOut)
	return out.String(), err
}

func TestGolden(t *testing.T) {
	tests := []struct {
		name, dir string
		wantErr   string
		nothing   bool
	}{
		{name: "v2", dir: "v2"},
		{name: "v1", dir: "v1"},
		{name: "toml", dir: "toml"},
		{name: "json", dir: "json"},
		{name: "subdir", dir: "subdir"},
		{name: "modroot", dir: "modroot/pkg/inner"},
		{name: "govet-settings", dir: "govet-settings"},
		{name: "uniq", dir: "uniq"},
		{name: "nolintlint", dir: "nolintlint"},
		{name: "staticcheck", dir: "staticcheck", nothing: true},
		{name: "golint", dir: "golint"},
		{name: "all-defaults", dir: "all-defaults"},
		{name: "grouper", dir: "grouper"},
		{name: "grouper-bad", dir: "grouper-bad", wantErr: "1 error(s) decoding:\n\n* cannot parse 'linters.settings.grouper.var-require-single-var' as bool: strconv.ParseBool: parsing \"yes\": invalid syntax"},
		{name: "dogsled", dir: "dogsled"},
		{name: "dogsled-bad", dir: "dogsled-bad", wantErr: "1 error(s) decoding:\n\n* cannot parse 'linters.settings.dogsled.max-blank-identifiers' as int: strconv.ParseInt: parsing \"abc\": invalid syntax"},
		{name: "nonamedreturns", dir: "nonamedreturns"},
		{name: "nonamedreturns-bad", dir: "nonamedreturns-bad", wantErr: "1 error(s) decoding:\n\n* cannot parse 'linters.settings.nonamedreturns.report-error-in-defer' as bool: strconv.ParseBool: parsing \"yes\": invalid syntax"},
		{name: "goheader", dir: "goheader"},
		{name: "goheader-bad", dir: "goheader-bad", wantErr: ".golangci.yml:8: goheader: unknown value type vars"},
		{name: "goheader-missing", dir: "goheader-missing", wantErr: ".golangci.yml:8: goheader: open nope.txt: no such file or directory"},
		{name: "empty", dir: "empty", nothing: true},
		{name: "only-unsupported", dir: "only-unsupported", nothing: true},
		{name: "broken-yaml", dir: "broken-yaml", wantErr: ".golangci.yml:2: did not find"},
		{name: "broken-toml", dir: "broken-toml", wantErr: ".golangci.toml:3: expected"},
		{name: "broken-json", dir: "broken-json", wantErr: ".golangci.json:3: "},
		{name: "wrong-type", dir: "wrong-type", wantErr: "1 error(s) decoding:\n\n* 'linters.enable[0]' expected type 'string', got unconvertible type 'map[string]interface {}', value: 'map[a:b]'"},
		{name: "bad-version", dir: "bad-version", wantErr: "can't load config: unsupported version of the configuration: \"3\" See https://golangci-lint.run/docs/product/migration-guide for migration instructions"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := run(t, filepath.Join("testdata", tc.dir))
			switch {
			case tc.wantErr != "":
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("error = %v, want one containing %q", err, tc.wantErr)
				}
				return
			case tc.nothing:
				if !errors.Is(err, ErrNothing) {
					t.Fatalf("error = %v, want ErrNothing", err)
				}
			case err != nil:
				t.Fatal(err)
			}
			golden := filepath.Join("testdata", tc.name+".golden")
			if *update {
				if err := os.WriteFile(golden, []byte(got), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			want, err := os.ReadFile(golden)
			if err != nil {
				t.Fatal(err)
			}
			if got != string(want) {
				t.Errorf("output differs from %s:\n%s", golden, got)
			}
		})
	}
}

func copyTree(t *testing.T, src string) string {
	t.Helper()
	dst := t.TempDir()
	entries, err := os.ReadDir(src)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if !e.IsDir() {
			b, err := os.ReadFile(filepath.Join(src, e.Name()))
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dst, e.Name()), b, 0o600); err != nil {
				t.Fatal(err)
			}
		}
	}
	return dst
}

func TestWriteRefusesToOverwriteWithoutForce(t *testing.T) {
	dir := copyTree(t, filepath.Join("testdata", "v2"))
	orig, _ := os.ReadFile(filepath.Join(dir, ".golangci.yml"))
	if _, err := run(t, "-write", dir); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(dir, ".vxlint.yml")
	first, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(target, []byte("sentinel\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := run(t, "-write", dir); err == nil || !strings.Contains(err.Error(), "-force") {
		t.Fatalf("second write error = %v, want a refusal that names -force", err)
	}
	if b, _ := os.ReadFile(target); string(b) != "sentinel\n" {
		t.Fatalf("file was overwritten without -force: %q", b)
	}
	if _, err := run(t, "-write", "-force", dir); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(target); string(b) != string(first) {
		t.Fatalf("-force wrote %q, want %q", b, first)
	}
	if after, _ := os.ReadFile(filepath.Join(dir, ".golangci.yml")); string(after) != string(orig) {
		t.Fatal("the original config was modified")
	}
}

func TestDryRunWritesNothing(t *testing.T) {
	dir := copyTree(t, filepath.Join("testdata", "v2"))
	if _, err := run(t, dir); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, ".vxlint.yml")); !os.IsNotExist(err) {
		t.Fatalf("a dry run created .vxlint.yml: %v", err)
	}
}

func TestNothingToMigrateWritesNothing(t *testing.T) {
	dir := copyTree(t, filepath.Join("testdata", "only-unsupported"))
	var out, errOut bytes.Buffer
	if err := Run([]string{"-write", dir}, &out, &errOut); !errors.Is(err, ErrNothing) {
		t.Fatalf("error = %v, want ErrNothing", err)
	}
	if !strings.Contains(errOut.String(), "nothing to migrate") {
		t.Fatalf("exit 1 without a reason on stderr: %q", errOut.String())
	}
	if _, err := os.Stat(filepath.Join(dir, ".vxlint.yml")); !os.IsNotExist(err) {
		t.Fatal("a .vxlint.yml was written with nothing to migrate")
	}
}

func TestJSONFormat(t *testing.T) {
	got, err := run(t, "-format", "json", filepath.Join("testdata", "json"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"status": "migrated"`, `"status": "partial"`, `"counts"`, `"config": "# yaml-language-server`} {
		if !strings.Contains(got, want) {
			t.Errorf("json output lacks %s:\n%s", want, got)
		}
	}
	if _, err := run(t, "-format", "xml", "."); err == nil {
		t.Error("an unknown format was accepted")
	}
}
