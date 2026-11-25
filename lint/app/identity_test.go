// Package app_test also holds the output-identity guard for hosted linters;
// CONTRIBUTING.md explains how to add a case.
package app_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/lint/app"
	"github.com/versatile-sh/vxc/lint/app/typedhost"
)

var knownDivergences = map[string]string{}

var identityMarker = regexp.MustCompile(`(?m)^-- (.+) --\n`)

func splitTxtar(src string) (files map[string]string, expected string) {
	files, expected, _ = splitCase(src)
	return files, expected
}

func splitCase(src string) (files map[string]string, expected string, exit string) {
	files = map[string]string{}
	idx := identityMarker.FindAllStringSubmatchIndex(src, -1)
	for i, m := range idx {
		end := len(src)
		if i+1 < len(idx) {
			end = idx[i+1][0]
		}
		name, body := src[m[2]:m[3]], src[m[1]:end]
		switch name {
		case "expected":
			expected = body
		case "exit":
			exit = strings.TrimSpace(body)
		default:
			files[name] = body
		}
	}
	return files, expected, exit
}

func TestHostedIdentity(t *testing.T) {
	paths, err := filepath.Glob(filepath.Join("testdata", "identity", "*.txtar"))
	if err != nil || len(paths) == 0 {
		t.Fatalf("no identity cases: %v", err)
	}
	for _, p := range paths {
		name := strings.TrimSuffix(filepath.Base(p), ".txtar")
		linter, _, _ := strings.Cut(name, ".")
		t.Run(name, func(t *testing.T) {
			if testing.Short() {
				t.Skip("runs the typed host on a module per linter")
			}
			if issue, ok := knownDivergences[linter]; ok {
				t.Logf("known divergence, tracked in %s", issue)
			}
			src, err := os.ReadFile(p)
			if err != nil {
				t.Fatal(err)
			}
			files, expected, exit := splitCase(string(src))
			settings := files["settings"]
			delete(files, "settings")
			dir := t.TempDir()
			for name, body := range files {
				full := filepath.Join(dir, name)
				if err := os.MkdirAll(filepath.Dir(full), 0o750); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(full, []byte(body), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			cfg := "version: \"2\"\nlinters:\n  default: none\n  enable: [" + linter + "]\n"
			if settings != "" {
				cfg += "  settings:\n    " + linter + ":\n" + settings
			}
			cfg += "  exclusions:\n    generated: disable\nissues:\n  max-issues-per-linter: 0\n  max-same-issues: 0\n  uniq-by-line: false\n"
			if err := os.WriteFile(filepath.Join(dir, ".golangci.yml"), []byte(cfg), 0o600); err != nil {
				t.Fatal(err)
			}
			var out, errOut bytes.Buffer
			t.Chdir(dir)
			wantExit := "0"
			if expected != "" {
				wantExit = "1"
			}
			if exit != "" {
				wantExit = exit
			}
			code := app.Tool{Host: typedhost.Host{}}.Main("vxlint", []string{"-delegate=false", "-no-cache", "."}, &out, &errOut)
			if strconv.Itoa(code) != wantExit {
				t.Fatalf("vxlint exit %d, golangci-lint %s:\n%s", code, wantExit, errOut.String())
			}
			got := normalise(out.String(), linter)
			if got == expected {
				return
			}
			if issue, ok := knownDivergences[linter]; ok {
				t.Logf("still diverges (%s):\n%s", issue, diffLines(expected, got))
				return
			}
			t.Fatalf("%s differs from golangci-lint (-golangci-lint +vxlint):\n%s", linter, diffLines(expected, got))
		})
	}
}

func normalise(out, linter string) string {
	var lines []string
	for _, l := range strings.Split(out, "\n") {
		if l == "" || strings.HasPrefix(l, "files=") || strings.HasPrefix(l, "typed:") {
			continue
		}
		lines = append(lines, l+" ("+linter+")")
	}
	sort.Slice(lines, func(i, j int) bool { return lines[i] < lines[j] })
	if len(lines) == 0 {
		return ""
	}
	return strings.Join(lines, "\n") + "\n"
}

func diffLines(want, got string) string {
	w, g := map[string]bool{}, map[string]bool{}
	for _, l := range strings.Split(want, "\n") {
		w[l] = true
	}
	var b strings.Builder
	for _, l := range strings.Split(got, "\n") {
		g[l] = true
		if l != "" && !w[l] {
			b.WriteString("+ " + l + "\n")
		}
	}
	for _, l := range strings.Split(want, "\n") {
		if l != "" && !g[l] {
			b.WriteString("- " + l + "\n")
		}
	}
	return b.String()
}

func TestEveryHostedLinterHasAnIdentityCase(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "coverage", "golangci.json"))
	if err != nil {
		t.Fatal(err)
	}
	var cov struct {
		Linters []struct{ Name, Status string }
	}
	if err := json.Unmarshal(raw, &cov); err != nil {
		t.Fatal(err)
	}
	hosted := 0
	for _, l := range cov.Linters {
		if l.Status != "hosted" {
			continue
		}
		hosted++
		if _, err := os.Stat(filepath.Join("testdata", "identity", l.Name+".txtar")); err != nil {
			t.Errorf("hosted linter %s has no testdata/identity/%s.txtar", l.Name, l.Name)
		}
	}
	if hosted == 0 {
		t.Fatal("no hosted linter found in coverage/golangci.json")
	}
}
