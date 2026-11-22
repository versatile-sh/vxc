package rules_test

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/lint/rules"
)

var (
	firstSentence = regexp.MustCompile(`^(.*?\.)(\s|$)`)
	zeroValue     = regexp.MustCompile(`; the zero value.*$`)
)

func TestEverySummaryIsTheFirstSentenceOfItsRuleDoc(t *testing.T) {
	dirs, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	seen := 0
	for _, d := range dirs {
		src := filepath.Join(d.Name(), d.Name()+".go")
		if !d.IsDir() {
			continue
		}
		if _, err := os.Stat(src); err != nil {
			continue
		}
		name, doc := ruleDoc(t, src)
		want := strings.Replace(firstSentence.FindStringSubmatch(doc)[1], "Rule reports", "Reports", 1)
		want = zeroValue.ReplaceAllString(want, ".")
		if got := rules.Summaries[name]; got != want {
			t.Errorf("Summaries[%q] = %q, want %q", name, got, want)
		}
		seen++
	}
	if seen != len(rules.Names()) {
		t.Errorf("read %d rule packages, the registry has %d rules", seen, len(rules.Names()))
	}
	for _, name := range append(rules.Names(), "nolint-unused") {
		if rules.Summaries[name] == "" || rules.Categories[name] == "" {
			t.Errorf("%s has no summary or no category", name)
		}
	}
}

var nameConst = regexp.MustCompile(`(?m)^const Name = "([^"]+)"`)

func ruleDoc(t *testing.T, src string) (name, doc string) {
	t.Helper()
	raw, err := os.ReadFile(src)
	if err != nil {
		t.Fatal(err)
	}
	m := nameConst.FindSubmatch(raw)
	if m == nil {
		t.Fatalf("%s has no Name constant", src)
	}
	f, err := parser.ParseFile(token.NewFileSet(), src, raw, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range f.Comments {
		text := c.Text()
		if strings.HasPrefix(text, "Rule reports") {
			return string(m[1]), strings.ReplaceAll(strings.TrimSpace(text), "\n", " ")
		}
	}
	t.Fatalf("%s has no Rule doc comment", src)
	return "", ""
}
