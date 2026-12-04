package main

import (
	"strings"
	"testing"
)

func TestWantNotesBecomeTheDiagNotesOfTheOracle(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{"x := 1 // want \"a b\"", "x := 1 //@ diag(re`a b`)"},
		{"x := 1 // want `a` \"b\\\\.c\"", "x := 1 //@ diag(re`a`), diag(re`b\\.c`)"},
		{"x := 1 // want \"tick ` here\"", "x := 1 //@ diag(re\"tick ` here\")"},
		{"x := 1 // OK // want \"a\"", "x := 1 // OK //@ diag(re`a`)"},
		{"x := 1 // want \"a\" name:\"fact\"", "x := 1 //@ diag(re`a`)"},
		{"x := 1 // want name:\"only a fact\"", "x := 1 // want name:\"only a fact\""},
		{"// want to keep this sentence", "// want to keep this sentence"},
		{"x := 1 // wanted \"a\"", "x := 1 // wanted \"a\""},
	} {
		got, _, err := converted(c.in)
		if err != nil || got != c.want {
			t.Errorf("%q: got %q, %v, want %q", c.in, got, err, c.want)
		}
	}
	if _, _, err := converted("x := 1 // want \"a\" +1"); err == nil {
		t.Error("a want note with an offset was converted")
	}
	_, n, _ := converted("a // want \"x\" \"y\"\nb\nc // want `z`")
	if n != 3 {
		t.Errorf("counted %d patterns, want 3", n)
	}
}

func TestImportsOfSiblingTestPackagesMoveUnderTheFixtureModule(t *testing.T) {
	src := "package a\n\nimport (\n\t\"fmt\"\n\n\t\"b\"\n\tx \"example.org/c\"\n\t\"other.org/d\"\n)\n"
	deps, out, err := siblings([]byte(src), map[string]bool{"b": true, "example.org/c": true})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(deps, ",") != "example.org/c,b" {
		t.Errorf("deps = %v", deps)
	}
	for _, want := range []string{"\t\"example.com/b\"\n", "\tx \"example.com/example.org/c\"\n", "\t\"other.org/d\"\n", "\t\"fmt\"\n"} {
		if !strings.Contains(string(out), want) {
			t.Errorf("no %q in:\n%s", want, out)
		}
	}
}

func TestSettingsBecomeAGoLiteralWithSortedKeys(t *testing.T) {
	got, err := goLiteral(`{"mode":["declare","shadow"],"max":3,"on":true,"deep":{"k":[{"a":1}]}}`)
	want := `{"deep": map[string]any{"k": []any{map[string]any{"a": 1}}}, "max": 3, "mode": []any{"declare", "shadow"}, "on": true}`
	if err != nil || got != want {
		t.Fatalf("got %s, %v\nwant %s", got, err, want)
	}
	if _, err := goLiteral(`["not", "an object"]`); err == nil {
		t.Fatal("a JSON array was accepted as settings")
	}
}

func TestALineIsSortedIntoItsBlock(t *testing.T) {
	src := "import (\n\t\"x/a\"\n\t\"x/c\"\n)\n"
	for line, want := range map[string]string{
		"\t\"x/b\"\n": "import (\n\t\"x/a\"\n\t\"x/b\"\n\t\"x/c\"\n)\n",
		"\t\"x/d\"\n": "import (\n\t\"x/a\"\n\t\"x/c\"\n\t\"x/d\"\n)\n",
		"\t\"x/0\"\n": "import (\n\t\"x/0\"\n\t\"x/a\"\n\t\"x/c\"\n)\n",
	} {
		got, err := sortedLine(src, "\t\"x/", line)
		if err != nil || got != want {
			t.Errorf("%q: got %q, %v", line, got, err)
		}
	}
	if _, err := sortedLine(src, "\t\"y/", "\t\"y/a\"\n"); err == nil {
		t.Error("a line was sorted into a block that does not exist")
	}
}

func TestNoticeTextWrapsAtTheWidth(t *testing.T) {
	got := wrapped("aa bb cc dd", 5)
	if got != "aa bb\ncc dd\n" {
		t.Fatalf("got %q", got)
	}
}
