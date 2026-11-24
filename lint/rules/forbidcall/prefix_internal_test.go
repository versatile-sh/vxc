package forbidcall

import (
	"math/rand/v2"
	"path"
	"regexp"
	"testing"
)

func TestCompiledMatchesEqualsTheRegexp(t *testing.T) {
	exprs := []string{
		`^fmt\.Print.*$`, `^context\.(Background|TODO)$`, `fmt\.Print`, `^fmt\.Print|log\.Fatal`, `^(?i)fmt\.print`, `(?i)^fmt\.print`,
		`(?m)^fmt\.Print`, `^(fmt|log)\.Print`, `^os\.Exit$`, `^$`, `.*`, `^`, `^fmt`, `^fmt\.`, `Print$`, `^a\.b|^a\.c`, `^[a-z]+\.Print`,
		`(^fmt\.Print)`, `^(?:fmt)\.Print`, `^fmt\.Print\b`, `\Afmt\.Print`, `^fmt\.Print.*|^x`,
	}
	r := rand.New(rand.NewPCG(11, 12))
	words := []string{"fmt", "log", "os", "context", "Print", "Println", "Exit", "Background", "TODO", "a", "b", "c", "x", "", "print", "FMT"}
	for _, expr := range exprs {
		c, err := compile(expr, "")
		if err != nil {
			t.Fatal(err)
		}
		for range 20000 {
			name := words[r.IntN(len(words))] + "." + words[r.IntN(len(words))]
			if r.IntN(4) == 0 {
				name = words[r.IntN(len(words))] + "\n" + name
			}
			if got, want := c.matches([]byte(name)), c.re.Match([]byte(name)); got != want {
				t.Fatalf("pattern %q on %q: matches %v, regexp %v", expr, name, got, want)
			}
		}
	}
}

func TestRelevantPackagesKeepEveryPossibleMatch(t *testing.T) {
	exprs := []string{`^fmt\.Print.*$`, `^context\.(Background|TODO)$`, `fmt\.Print`, `^os\.Exit$`, `^a\.b|^a\.c`, `^(fmt|log)\.Print`, `^f`, `^fmt\.`, `^fmt`, `^$`, `.*`, `^zz`}
	pkgs := []string{"fmt", "f", "fm", "fmtx", "context", "os", "a", "log", "zz", "zzz", "", "b", "v2", "x_y"}
	names := []string{"Print", "Println", "Background", "TODO", "Exit", "b", "c", "", "f", "mt.Print", "Printf"}
	for _, expr := range exprs {
		c, err := compile(expr, "")
		if err != nil {
			t.Fatal(err)
		}
		for _, pkg := range pkgs {
			if relevant([]compiled{c}, pkg) {
				continue
			}
			for _, name := range names {
				if c.re.MatchString(pkg + "." + name) {
					t.Fatalf("pattern %q matches %q but package %q is pruned", expr, pkg+"."+name, pkg)
				}
			}
		}
	}
}

func TestPkgNameEqualsTheRegexpForm(t *testing.T) {
	versionDir := regexp.MustCompile(`^v[0-9]+$`)
	reference := func(importPath string) string {
		base := path.Base(importPath)
		if dir := path.Dir(importPath); dir != "." && versionDir.MatchString(base) {
			return path.Base(dir)
		}
		return base
	}
	for _, p := range []string{"fmt", "v2", "v", "v0", "v10", "va", "V2", "x/v2", "x/y/v3", "a/b", "github.com/x/y/v12", "x/v2/", "", "/v2", "x//v2", "v2/x", "x/v2a", "x/v-2"} {
		if got, want := pkgName(p), reference(p); got != want {
			t.Fatalf("pkgName(%q) = %q, reference %q", p, got, want)
		}
	}
}
