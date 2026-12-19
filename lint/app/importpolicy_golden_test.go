package app_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/lint/app"
)

var divergences = map[string]string{
	"67-cfg-v1-config":     "golangci-lint 2.15.0 rejects a version 1 file (exit 3); vxlint reads it, so the findings print and the exit is 1 (#517)",
	"97-host-loader-error": "an import the loader rejects (an internal package of the standard library) is not noticed; golangci-lint prints a typecheck issue for the package (#334)",
}

var failures = map[string]string{
	"18-mode-unknown":           "bogus is not a known list mode",
	"21-files-only-rule":        "must have an Allow and/or Deny package list",
	"22-deny-empty-list":        "must have an Allow and/or Deny package list",
	"55-cfg-list-mode-number":   "is not a known list mode",
	"104-rule-only-list-mode":   "must have an Allow and/or Deny package list",
	"105-rule-only-unknown-key": "must have an Allow and/or Deny package list",
	"49-cfg-deny-without-pkg":   "r: deny contains an empty package",
	"50-cfg-deny-pkg-empty":     "r: deny contains an empty package",
	"51-cfg-allow-empty-entry":  "r: allow contains an empty package",
}

type vxFinding struct {
	File    string `json:"file"`
	Line    int    `json:"line"`
	Col     int    `json:"col"`
	Rule    string `json:"rule"`
	Message string `json:"message"`
}

var (
	repeat  = regexp.MustCompile(`\{\{rep (\S+?) (\d+)\}\}`)
	rawByte = regexp.MustCompile(`\{\{byte ([0-9a-f]{2})\}\}`)
)

func expand(src string) string {
	src = repeat.ReplaceAllStringFunc(src, func(m string) string {
		sub := repeat.FindStringSubmatch(m)
		n, _ := strconv.Atoi(sub[2])
		return strings.Repeat(sub[1], n)
	})
	return rawByte.ReplaceAllStringFunc(src, func(m string) string {
		n, _ := strconv.ParseUint(rawByte.FindStringSubmatch(m)[1], 16, 8)
		return string([]byte{byte(n)})
	})
}

func materialise(t *testing.T, caseDir string) string {
	t.Helper()
	out, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	err = filepath.WalkDir(caseDir, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(caseDir, p)
		rel = filepath.ToSlash(rel)
		if markers[rel] {
			return nil
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		target := filepath.Join(out, filepath.FromSlash(rel))
		if strings.HasSuffix(rel, ".go.txt") || strings.HasSuffix(rel, "go.mod.txt") {
			target = strings.TrimSuffix(target, ".txt")
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		return os.WriteFile(target, []byte(expand(string(data))), 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func fakeGoroot(t *testing.T, extra []string) string {
	t.Helper()
	out, err := exec.Command("go", "env", "GOROOT").Output()
	if err != nil {
		t.Fatal(err)
	}
	real := strings.TrimSpace(string(out))
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "src"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := mirrorSrc(filepath.Join(real, "src"), filepath.Join(root, "src")); err != nil {
		t.Fatal(err)
	}
	for _, d := range extra {
		if err := os.MkdirAll(filepath.Join(root, "src", d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func mirrorSrc(from, to string) error {
	return filepath.WalkDir(from, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(from, p)
		if err != nil {
			return err
		}
		dst := filepath.Join(to, rel)
		if d.IsDir() {
			return os.MkdirAll(dst, 0o755)
		}
		if filepath.Dir(p) != from && filepath.Ext(p) != ".go" {
			return nil
		}
		return os.Symlink(p, dst)
	})
}

func canon(lines []string) string {
	key := func(l string) string {
		if m := regexp.MustCompile(`^(.+?:\d+(?::\d+)?:) `).FindStringSubmatch(l); m != nil {
			return m[1]
		}
		return ""
	}
	var out []string
	for i := 0; i < len(lines); {
		j := i + 1
		for k := key(lines[i]); k != "" && j < len(lines) && key(lines[j]) == k; j++ {
		}
		group := append([]string(nil), lines[i:j]...)
		sort.Strings(group)
		out = append(out, group...)
		i = j
	}
	return strings.Join(out, "\n")
}

func render(prefix string, found []vxFinding) string {
	var lines []string
	for _, f := range found {
		name := prefix + filepath.ToSlash(f.File)
		at := fmt.Sprintf("%d:%d", f.Line, f.Col)
		if f.Col == 0 {
			at = strconv.Itoa(f.Line)
		}
		linter := "depguard"
		if f.Rule == "typecheck" {
			linter = f.Rule
		}
		lines = append(lines, fmt.Sprintf("%s:%s: %s (%s)", name, at, f.Message, linter))
	}
	return canon(lines)
}

func fields(path string) []string {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	return strings.Fields(string(b))
}

func runVxlint(t *testing.T, caseDir, tree string) (stdout string, exit int, stderr string) {
	t.Helper()
	if _, err := os.Stat(filepath.Join(caseDir, "GITINIT")); err == nil {
		if err := exec.Command("git", "-C", tree, "init", "-q").Run(); err != nil {
			t.Fatal(err)
		}
	}
	if b, err := os.ReadFile(filepath.Join(caseDir, "extra-goroot-dirs")); err == nil {
		t.Setenv("GOROOT", fakeGoroot(t, strings.Fields(string(b))))
	}
	target := "./..."
	if b, err := os.ReadFile(filepath.Join(caseDir, "cwd")); err == nil {
		target = "./" + strings.TrimSpace(string(b)) + "/..."
	}
	wd, prefix := tree, ""
	args := []string{"-delegate=false", "-no-cache", "-workers", "2", "-format", "json"}
	given := fields(filepath.Join(caseDir, "args"))
	for i := 0; i < len(given); i++ {
		a := given[i]
		switch {
		case a == "--fix":
		case a == "-c" && i+1 < len(given):
			i++
			args = append(args, "-config", given[i])
		case strings.HasPrefix(a, "--build-tags="):
			args = append(args, "-tags", strings.TrimPrefix(a, "--build-tags="))
		}
	}
	t.Chdir(wd)
	var out, errOut bytes.Buffer
	code := app.Tool{}.Main("vxlint", append(args, target), &out, &errOut)
	var found []vxFinding
	if out.Len() > 0 {
		if err := json.Unmarshal(out.Bytes(), &found); err != nil {
			t.Fatalf("vxlint json: %v\n%s", err, out.String())
		}
	}
	switch code {
	case 2:
		return "", 3, errOut.String()
	case 0, 1:
		if len(found) > 0 {
			code = 1
		}
		return render(prefix, found), code, errOut.String()
	}
	return "", code, errOut.String()
}

const specRoot = "../rules/importpolicy/testdata/spec"

func readFile(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func cases(t *testing.T) []string {
	t.Helper()
	dirs, err := filepath.Glob(filepath.Join(specRoot, "[0-9]*"))
	if err != nil || len(dirs) == 0 {
		t.Fatalf("no spec cases under %s: %v", specRoot, err)
	}
	return dirs
}

func TestImportPolicyGoldens(t *testing.T) {
	abs, err := filepath.Abs(specRoot)
	if err != nil {
		t.Fatal(err)
	}
	passed, total := 0, 0
	for _, dir := range cases(t) {
		name := filepath.Base(dir)
		total++
		t.Run(name, func(t *testing.T) {
			want := strings.TrimRight(readFile(t, filepath.Join(abs, name, "expected.txt")), "\n")
			wantExit, _ := strconv.Atoi(strings.TrimSpace(readFile(t, filepath.Join(abs, name, "exit"))))
			caseDir := filepath.Join(abs, name)
			got, exit, stderr := runVxlint(t, caseDir, materialise(t, caseDir))
			got = strings.TrimRight(got, "\n")
			same := got == want && exit == wantExit
			if cause, ok := failures[name]; ok && !strings.Contains(stderr, cause) {
				t.Fatalf("stderr %q does not name the cause %q", stderr, cause)
			}
			why, divergent := divergences[name]
			switch {
			case same && divergent:
				t.Fatalf("listed as a divergence (%s) but now matches: drop it from the list", why)
			case same:
				passed++
			case divergent:
				t.Logf("divergence: %s", why)
			default:
				t.Fatalf("exit %d, want %d\n--- got\n%s\n--- want\n%s\n--- stderr\n%s", exit, wantExit, got, want, stderr)
			}
		})
	}
	t.Logf("%d of %d cases match, %d documented divergences", passed, total, len(divergences))
}

var markers = map[string]bool{
	"NOTE": true, "expected.txt": true, "expected.json": true, "expected.stderr": true,
	"exit": true, "args": true, "cwd": true, "GITINIT": true, "extra-goroot-dirs": true,
}
