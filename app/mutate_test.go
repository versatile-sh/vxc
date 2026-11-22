package app_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/versatile-sh/go-versatile/app"
)

func mutateCorpus(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	files := map[string]string{
		"go.mod":         "module example.com/m\n\ngo 1.22\n",
		"lib/lib.go":     "package lib\n\n// Add sums two numbers.\nfunc Add(a, b int) int {\n\treturn a + b\n}\n\n// Mul multiplies.\nfunc Mul(a, b int) int {\n\treturn a * b\n}\n",
		"core/core.go":   "package core\n\n// Name returns x.\nfunc Name() string {\n\treturn \"x\"\n}\n",
		"store/store.go": "package store\n\n// Get returns y.\nfunc Get() string {\n\treturn \"y\"\n}\n",
	}
	for name, body := range files {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestMutateFindsEveryInjectedViolationAndLeavesTheCorpusAlone(t *testing.T) {
	corpus := mutateCorpus(t)
	before, err := os.ReadFile(filepath.Join(corpus, "lib/lib.go"))
	if err != nil {
		t.Fatal(err)
	}
	for _, rule := range []string{"doc-comment", "clock-seam", "env-root", "layout", "adr-ref"} {
		work := t.TempDir()
		var out, errOut bytes.Buffer
		args := []string{"mutate", "-corpus", corpus, "-rule", rule, "-n", "3", "-seed", "5", "-tools", "gvlint", "-work", work}
		if err := app.Bench(args, &out, &errOut); err != nil {
			t.Fatalf("%s: %v\n%s", rule, err, errOut.String())
		}
		if !strings.Contains(out.String(), "gvlint    recall 3/3") && !strings.Contains(out.String(), "recall 2/2") {
			t.Errorf("%s: gvlint missed an injected violation:\n%s", rule, out.String())
		}
		if left, _ := os.ReadDir(work); len(left) != 0 {
			t.Errorf("%s: %d mutant copies left behind", rule, len(left))
		}
	}
	after, err := os.ReadFile(filepath.Join(corpus, "lib/lib.go"))
	if err != nil || !bytes.Equal(before, after) {
		t.Fatalf("the original corpus changed: %v", err)
	}
}

func TestMutateIsDeterministicForASeed(t *testing.T) {
	corpus := mutateCorpus(t)
	run := func(seed string) string {
		var out bytes.Buffer
		args := []string{"mutate", "-corpus", corpus, "-rule", "clock-seam", "-n", "2", "-seed", seed, "-tools", "gvlint", "-work", t.TempDir()}
		if err := app.Bench(args, &out, &bytes.Buffer{}); err != nil {
			t.Fatal(err)
		}
		return out.String()
	}
	first, second := run("1"), run("1")
	if first != second {
		t.Error("the same seed gave different mutants")
	}
}

func TestMutateRejectsBadInvocations(t *testing.T) {
	corpus := mutateCorpus(t)
	for _, args := range [][]string{
		{"mutate", "-rule", "doc-comment"},
		{"mutate", "-corpus", corpus, "-rule", "nope"},
		{"mutate", "-corpus", corpus, "-rule", "doc-comment", "-tools", "golangci"},
		{"mutate", "-corpus", corpus, "-rule", "doc-comment", "-tools", "eslint"},
		{"mutate", "-corpus", corpus, "-rule", "doc-comment", "-n", "0"},
	} {
		if err := app.Bench(args, &bytes.Buffer{}, &bytes.Buffer{}); err == nil {
			t.Errorf("%v: no error", args)
		}
	}
}

func TestMutateReportsRecallWilsonIntervalAndMcNemarForAToolPair(t *testing.T) {
	corpus := mutateCorpus(t)
	var out bytes.Buffer
	args := []string{"mutate", "-corpus", corpus, "-rule", "doc-comment", "-n", "4", "-tools", "gvlint,gvlint", "-work", t.TempDir()}
	if err := app.Bench(args, &out, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Wilson 95%", "McNemar gvlint vs gvlint", "b=0", "c=0", "p = 1"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("report lacks %q:\n%s", want, out.String())
		}
	}
}
