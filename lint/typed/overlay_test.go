package typed

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestReadOverlayResolvesPathsAsTheGoCommandDoes(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "o.json"), []byte(`{"Replace": {"a.go": "b.go", "/abs/c.go": "", "d.go": "/abs/e.go"}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	got := readOverlay("-mod=mod --overlay=nothere.json -overlay=o.json", dir)
	want := map[string]string{filepath.Join(dir, "a.go"): filepath.Join(dir, "b.go"), "/abs/c.go": "", filepath.Join(dir, "d.go"): "/abs/e.go"}
	if len(got) != len(want) {
		t.Fatalf("readOverlay = %v, want %v", got, want)
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("readOverlay[%s] = %q, want %q", k, got[k], v)
		}
	}
	if m := readOverlay("-mod=mod", dir); m != nil {
		t.Errorf("readOverlay without -overlay = %v", m)
	}
}

func TestReadOverlaySplitsQuotedGoFlagsRelativeToTheWorkingDirectory(t *testing.T) {
	cwd := t.TempDir()
	if err := os.MkdirAll(filepath.Join(cwd, "my dir"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(cwd, "my dir", "o.json"), []byte(`{"Replace": {"a.go": "b.go"}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, flags := range []string{`-mod=mod '-overlay=my dir/o.json'`, "\t\"-overlay=my dir/o.json\"\n"} {
		got := readOverlay(flags, cwd)
		if got[filepath.Join(cwd, "a.go")] != filepath.Join(cwd, "b.go") || len(got) != 1 {
			t.Errorf("readOverlay(%q) = %v", flags, got)
		}
	}
	if got := readOverlay(`-overlay="my dir/o.json`, cwd); got != nil {
		t.Errorf("unterminated quote: readOverlay = %v, want nil", got)
	}
}

func TestSplitGoFlagsMatchesTheGoCommand(t *testing.T) {
	cases := map[string][]string{
		"":               nil,
		"  -a   -b ":     {"-a", "-b"},
		`-a "b c" 'd e'`: {"-a", "b c", "d e"},
		`"-x=y z"`:       {"-x=y z"},
		`'it"s'`:         {`it"s`},
	}
	for in, want := range cases {
		got, err := splitGoFlags(in)
		if err != nil || !slices.Equal(got, want) {
			t.Errorf("splitGoFlags(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	if _, err := splitGoFlags(`-a 'b`); err == nil {
		t.Error("splitGoFlags with an unterminated quote: no error")
	}
}
